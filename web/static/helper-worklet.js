"use strict";

// Plays the PCM received from QuickCast Audio. The small buffer absorbs network
// jitter; when it grows too much the oldest audio is dropped to stay in sync.
const TARGET_FRAMES = 48000 * 0.04;
const MAX_FRAMES = 48000 * 0.15;

class HelperPlayer extends AudioWorkletProcessor {
  constructor() {
    super();
    this.chunks = [];
    this.offset = 0; // frames already played from chunks[0]
    this.frames = 0; // frames waiting
    this.buffering = true;
    this.port.onmessage = (e) => {
      const chunk = new Int16Array(e.data);
      this.chunks.push(chunk);
      this.frames += chunk.length / 2;
      if (this.frames > MAX_FRAMES) this.skip(this.frames - TARGET_FRAMES);
    };
  }

  skip(count) {
    while (count > 0 && this.chunks.length > 0) {
      const available = this.chunks[0].length / 2 - this.offset;
      const used = Math.min(available, count);
      this.offset += used;
      this.frames -= used;
      count -= used;
      if (used === available) {
        this.chunks.shift();
        this.offset = 0;
      }
    }
  }

  process(_inputs, outputs) {
    const [left, right] = outputs[0];
    if (this.buffering && this.frames < TARGET_FRAMES) return true;
    this.buffering = false;
    for (let i = 0; i < left.length; i++) {
      if (this.frames === 0) {
        this.buffering = true;
        break;
      }
      const chunk = this.chunks[0];
      left[i] = chunk[this.offset * 2] / 32768;
      right[i] = chunk[this.offset * 2 + 1] / 32768;
      this.skip(1);
    }
    return true;
  }
}

registerProcessor("helper-player", HelperPlayer);
