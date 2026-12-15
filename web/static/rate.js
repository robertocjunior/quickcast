// Decides how much upload each viewer gets. Every viewer has its own P2P
// connection, and WebRTC only controls each one separately; this keeps their
// sum within what the presenter's link can take.
(function (root) {
  "use strict";

  const MIN_VIDEO_BPS = 300_000;
  const AUDIO_BPS = 128_000;
  const START_BUDGET_BPS = 20_000_000;
  const MIN_BUDGET_BPS = 1_000_000;

  // Good quality with H.264, and how much the newer codecs need for the same.
  const TARGET_BPS = { "1080p60": 10_000_000, "1080p30": 6_000_000, "720p30": 3_000_000 };
  const CODEC_COST = { "video/AV1": 0.6, "video/H265": 0.65, "video/VP9": 0.7 };

  function targetBitrate(quality, codec) {
    return Math.round((TARGET_BPS[quality] || TARGET_BPS["1080p30"]) * (CODEC_COST[codec] || 1));
  }

  // Splits the budget: a viewer that cannot receive its full share leaves the
  // rest to the others. Each peer is { id, target, limit? }.
  function allocate(peers, budget) {
    const caps = new Map();
    const wants = peers
      .map((p) => ({ id: p.id, want: Math.min(p.target, p.limit || Infinity) }))
      .sort((a, b) => a.want - b.want);
    let left = budget - peers.length * AUDIO_BPS;
    wants.forEach((p, i) => {
      const cap = Math.max(MIN_VIDEO_BPS, Math.min(p.want, left / (wants.length - i)));
      caps.set(p.id, Math.round(cap));
      left -= cap;
    });
    return caps;
  }

  // One viewer with a bad link is its own problem: WebRTC lowers that
  // connection alone. Trouble in most of them points to the presenter's upload.
  function isCongested(samples) {
    if (samples.length === 0) return false;
    const bad = samples.filter((s) => s.loss > 0.05 || (s.baseRtt > 0 && s.rtt > s.baseRtt * 1.5 + 0.1));
    return bad.length > samples.length / 2;
  }

  // Backs off quickly and recovers slowly. limit is the user's setting in bps,
  // or 0 for automatic. sentBps is what actually left the machine.
  function nextBudget(budget, { congested, sentBps, wantedBps, limit }) {
    const ceiling = limit || Math.max(START_BUDGET_BPS, wantedBps);
    if (congested) {
      return Math.max(MIN_BUDGET_BPS, Math.min(budget, sentBps || budget) * 0.8);
    }
    return Math.min(ceiling, budget * 1.05);
  }

  // Order of preference. Hardware encoders come first because each viewer is a
  // separate encode: software AV1/VP9 would take the CPU away from the game.
  const HARDWARE_RANK = ["video/AV1", "video/H265", "video/VP9", "video/H264"];
  const SOFTWARE_RANK = ["video/VP9", "video/H264", "video/VP8", "video/AV1", "video/H265"];

  // codecs: [{ mimeType, sdpFmtpLine, hardware }]. Retransmission and FEC
  // entries keep their place after the real codecs.
  function sortCodecs(codecs) {
    const rank = (c) => {
      const hw = c.hardware ? HARDWARE_RANK.indexOf(c.mimeType) : -1;
      if (hw >= 0) return hw;
      const sw = SOFTWARE_RANK.indexOf(c.mimeType);
      return sw >= 0 ? 10 + sw : 100;
    };
    // H.264 High compresses better than Baseline.
    const profile = (c) => (/profile-level-id=64/i.test(c.sdpFmtpLine || "") ? 0 : 1);
    return codecs
      .map((c, i) => ({ c, i }))
      .sort((a, b) => rank(a.c) - rank(b.c) || profile(a.c) - profile(b.c) || a.i - b.i)
      .map((x) => x.c);
  }

  function editFmtp(sdp, matches, params) {
    const lines = sdp.split("\r\n");
    const types = new Set();
    for (const line of lines) {
      const m = line.match(/^a=rtpmap:(\d+) ([^/]+)\//);
      if (m && matches(m[2].toUpperCase())) types.add(m[1]);
    }
    const render = (existing) => {
      const all = new Map(existing.split(";").map((p) => p.trim()).filter(Boolean).map((p) => {
        const at = p.indexOf("=");
        return at < 0 ? [p, null] : [p.slice(0, at), p.slice(at + 1)];
      }));
      for (const [k, v] of Object.entries(params)) all.set(k, String(v));
      return Array.from(all, ([k, v]) => (v === null ? k : `${k}=${v}`)).join(";");
    };
    const out = [];
    const hasFmtp = new Set(lines.map((l) => (l.match(/^a=fmtp:(\d+) /) || [])[1]).filter(Boolean));
    for (const line of lines) {
      const fmtp = line.match(/^a=fmtp:(\d+) (.*)$/);
      if (fmtp && types.has(fmtp[1])) {
        out.push(`a=fmtp:${fmtp[1]} ${render(fmtp[2])}`);
        continue;
      }
      out.push(line);
      const map = line.match(/^a=rtpmap:(\d+) /);
      if (map && types.has(map[1]) && !hasFmtp.has(map[1])) {
        out.push(`a=fmtp:${map[1]} ${render("")}`);
      }
    }
    return out.join("\r\n");
  }

  // Browsers default Opus to mono at a voice bitrate.
  function withStereoOpus(sdp) {
    return editFmtp(sdp, (name) => name === "OPUS", {
      stereo: 1,
      "sprop-stereo": 1,
      maxaveragebitrate: AUDIO_BPS,
      useinbandfec: 1
    });
  }

  // Skips the blurry first seconds while Chrome probes up from 300 kbps.
  function withStartBitrate(sdp, bps) {
    const video = new Set(["AV1", "H264", "H265", "VP8", "VP9"]);
    return editFmtp(sdp, (name) => video.has(name), { "x-google-start-bitrate": Math.round(bps / 1000) });
  }

  const api = {
    AUDIO_BPS, START_BUDGET_BPS,
    targetBitrate, allocate, isCongested, nextBudget, sortCodecs, withStereoOpus, withStartBitrate
  };
  if (typeof module === "object" && module.exports) module.exports = api;
  else root.QuickCastRate = api;
})(globalThis);
