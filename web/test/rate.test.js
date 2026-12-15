"use strict";
const test = require("node:test");
const assert = require("node:assert/strict");
const rate = require("../static/rate.js");

const sum = (caps) => Array.from(caps.values()).reduce((a, b) => a + b, 0);

test("a single viewer gets the full target", () => {
  assert.equal(rate.allocate([{ id: "a", target: 6e6 }], 20e6).get("a"), 6e6);
});

test("viewers share the budget without exceeding it", () => {
  const peers = ["a", "b", "c", "d"].map((id) => ({ id, target: 10e6 }));
  const caps = rate.allocate(peers, 20e6);
  assert.ok(sum(caps) + 4 * rate.AUDIO_BPS <= 20e6 + 4);
  assert.equal(new Set(caps.values()).size, 1);
});

test("a slow viewer leaves its share to the others", () => {
  const caps = rate.allocate([{ id: "slow", target: 10e6, limit: 1e6 }, { id: "fast", target: 10e6 }], 10e6);
  assert.equal(caps.get("slow"), 1e6);
  assert.ok(caps.get("fast") > 8e6);
});

test("congestion needs most viewers to be affected", () => {
  const ok = { loss: 0, rtt: 0.03, baseRtt: 0.03 };
  const lossy = { loss: 0.1, rtt: 0.03, baseRtt: 0.03 };
  const bloated = { loss: 0, rtt: 0.4, baseRtt: 0.03 };
  assert.equal(rate.isCongested([]), false);
  assert.equal(rate.isCongested([ok, ok, lossy]), false);
  assert.equal(rate.isCongested([ok, lossy, bloated]), true);
});

test("the budget backs off from what was sent and recovers up to the limit", () => {
  const down = rate.nextBudget(20e6, { congested: true, sentBps: 10e6, wantedBps: 40e6, limit: 0 });
  assert.equal(down, 8e6);
  let b = down;
  for (let i = 0; i < 100; i++) b = rate.nextBudget(b, { congested: false, sentBps: b, wantedBps: 40e6, limit: 12e6 });
  assert.equal(b, 12e6);
});

test("hardware codecs win, then efficient software ones", () => {
  const codecs = [
    { mimeType: "video/VP8" }, { mimeType: "video/rtx" },
    { mimeType: "video/H264", sdpFmtpLine: "profile-level-id=42e01f", hardware: true },
    { mimeType: "video/H264", sdpFmtpLine: "profile-level-id=640034", hardware: true },
    { mimeType: "video/VP9" }, { mimeType: "video/AV1" }
  ];
  const order = rate.sortCodecs(codecs);
  assert.equal(order[0].sdpFmtpLine, "profile-level-id=640034");
  assert.deepEqual(order.slice(2).map((c) => c.mimeType), ["video/VP9", "video/VP8", "video/AV1", "video/rtx"]);
});

test("SDP edits are idempotent and touch only the right codec", () => {
  const sdp = ["v=0", "a=rtpmap:111 opus/48000/2", "a=fmtp:111 minptime=10;useinbandfec=1",
    "a=rtpmap:96 VP8/90000", "a=rtpmap:97 rtx/90000", "a=fmtp:97 apt=96", ""].join("\r\n");
  const once = rate.withStereoOpus(sdp);
  assert.match(once, /a=fmtp:111 minptime=10;useinbandfec=1;stereo=1;/);
  assert.equal(rate.withStereoOpus(once), once);
  const started = rate.withStartBitrate(sdp, 2.5e6);
  assert.match(started, /a=rtpmap:96 VP8\/90000\r\na=fmtp:96 x-google-start-bitrate=2500\r\n/);
  assert.match(started, /a=fmtp:97 apt=96\r\n/);
});
