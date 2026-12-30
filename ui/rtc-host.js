async function rtcHost(c) {
  let peer,
    id = "",
    lastGood = 0;
  const release = () => {
    peer?.close();
    peer = null;
    c.eco = false;
  };
  c.release = release;
  while (casting === c) {
    try {
      const path = "rtc-host?stream=" + c.id;
      const msg = await (await api(path)).json();
      if (casting !== c) break;
      lastGood = Date.now();
      if (id !== msg.id) {
        release();
        id = msg.id;
      }
      if (id && msg.offer && !peer && window.RTCPeerConnection) {
        const conn = (peer = new RTCPeerConnection({ iceServers: [] }));
        await conn.setRemoteDescription({ type: "offer", sdp: msg.offer });
        const track = c.video.srcObject.getVideoTracks()[0];
        const sender = conn.addTrack(track, c.video.srcObject);
        await conn.setLocalDescription(await conn.createAnswer());
        for (let i = 0; i < 30 && conn.iceGatheringState !== "complete"; i++)
          await new Promise((r) => setTimeout(r, 50));
        if (casting !== c) break;
        await api(
          path + "&id=" + encodeURIComponent(id),
          conn.localDescription.sdp,
        );
        let factor = 1,
          checked = 0,
          good = 0;
        c.tune = async () => {
          if (!peer || peer !== conn) return;
          const [w, h, f] = profiles[select.value],
            p = sender.getParameters(),
            s = track.getSettings();
          if (!p.encodings?.length) return;
          Object.assign(p.encodings[0], {
            maxBitrate: Math.round(
              factor * (w > 2000 ? 24000000 : w > 1500 ? 14000000 : 7000000),
            ),
            maxFramerate: f,
            scaleResolutionDownBy: Math.max(
              1,
              (s.width || w) / w,
              (s.height || h) / h,
            ),
          });
          await sender.setParameters(p).catch(() => {});
        };
        c.adapt = async () => {
          if (peer !== conn || Date.now() - checked < 2000) return;
          checked = Date.now();
          let congested = false,
            valid = false;
          const stats = await sender.getStats();
          stats.forEach((v) => {
            if (
              v.type === "remote-inbound-rtp" &&
              (Number.isFinite(v.roundTripTime) ||
                Number.isFinite(v.fractionLost))
            ) {
              valid = true;
              if (v.roundTripTime > 0.18 || v.fractionLost > 0.04)
                congested = true;
            }
            if (
              v.type === "outbound-rtp" &&
              v.qualityLimitationReason === "bandwidth"
            ) {
              valid = true;
              congested = true;
            }
          });
          if (!valid) return;
          const previous = factor;
          if (congested) {
            factor = Math.max(0.35, factor * 0.8);
            good = 0;
          } else if (++good >= 3) {
            factor = Math.min(1, factor + 0.1);
            good = 0;
          }
          if (previous !== factor) await c.tune();
        };
        await c.tune();
      }
      c.eco = peer?.connectionState === "connected" && !msg.jpeg;
      if (peer?.connectionState === "connected")
        await c.adapt?.().catch(() => {});
      if (c.eco) $("castingStats").textContent = "WebRTC · 安卓直连";
    } catch {
      if (Date.now() - lastGood > 2500) {
        release();
        if (casting === c) stopCast();
        return;
      }
    }
    await new Promise((r) => setTimeout(r, 550));
  }
  release();
}
