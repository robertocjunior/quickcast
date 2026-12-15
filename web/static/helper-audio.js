(() => {
  "use strict";

  // Keep in sync with listenAddr in cmd/quickcast-audio.
  const HELPER_URL = "ws://127.0.0.1:47810/audio";
  const RETRY_MS = 3000;

  // start returns a live audio track right away. It is silent until QuickCast
  // Audio answers, so opening the program later needs no renegotiation.
  // onStatus receives: connecting, pending, live, missing, denied or error.
  async function start(onStatus) {
    const ctx = new AudioContext({ sampleRate: 48000, latencyHint: "interactive" });
    let node;
    try {
      await ctx.audioWorklet.addModule("/static/helper-worklet.js");
      node = new AudioWorkletNode(ctx, "helper-player", {
        numberOfInputs: 0,
        outputChannelCount: [2]
      });
    } catch (err) {
      ctx.close();
      throw err;
    }
    const output = new MediaStreamAudioDestinationNode(ctx, { channelCount: 2 });
    node.connect(output);
    ctx.resume().catch(() => {});

    let ws = null;
    let retryId = null;
    let stopped = false;

    function connect() {
      if (stopped) return;
      let last = "missing";
      onStatus("connecting");
      try {
        ws = new WebSocket(HELPER_URL);
      } catch {
        onStatus("missing"); // Safari blocks loopback from secure pages.
        return;
      }
      ws.binaryType = "arraybuffer";
      ws.onmessage = (event) => {
        if (stopped) return;
        if (typeof event.data !== "string") {
          node.port.postMessage(event.data, [event.data]);
          return;
        }
        const msg = JSON.parse(event.data);
        if (msg.type === "pending" || msg.type === "denied" || msg.type === "error") {
          last = msg.type;
          onStatus(last);
        } else if (msg.type === "target") {
          last = "missing";
          onStatus("live");
        }
      };
      ws.onclose = () => {
        if (stopped) return;
        if (last === "denied") return; // The program only asks once per run.
        onStatus(last === "error" ? "error" : "missing");
        retryId = setTimeout(connect, RETRY_MS);
      };
    }
    connect();

    return {
      track: output.stream.getAudioTracks()[0],
      stop() {
        stopped = true;
        clearTimeout(retryId);
        if (ws) ws.close();
        ctx.close().catch(() => {});
      }
    };
  }

  window.QuickCastHelperAudio = { start };
})();
