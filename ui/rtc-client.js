// Local Android WebView only. Signalling uses the existing certificate-pinned client.
if (window.LDnative) {
  let session;
  window.quitRtc = () => {
    session?.stop(false);
  };
  window.tryRtc = async (generation) => {
    if (session || !window.LinkVideo || !window.RTCPeerConnection)
      throw Error();
    const id = Array.from(crypto.getRandomValues(new Uint8Array(12)), (v) =>
      v.toString(16).padStart(2, "0"),
    ).join("");
    const conn = new RTCPeerConnection({ iceServers: [] });
    const video = document.createElement("video");
    video.muted = true;
    video.autoplay = true;
    video.playsInline = true;
    video.className = "rtc-video";
    let started = false,
      alive = true,
      last = Date.now(),
      prev,
      scale = 0;
    const signal = (s = "") => JSON.parse(LinkVideo.signal(generation, id, s));
    const stop = (fallback = true) => {
      if (!alive) return;
      alive = false;
      session = null;
      window.rtcActive = false;
      conn.close();
      video.remove();
      document.documentElement.classList.remove("cinema");
      if (fallback) LinkVideo.fallback(generation);
    };
    session = { stop };
    try {
      const tr = conn.addTransceiver("video", { direction: "recvonly" });
      if (tr.setCodecPreferences && window.RTCRtpReceiver?.getCapabilities) {
        const codecs = RTCRtpReceiver.getCapabilities("video")?.codecs || [];
        if (codecs.length)
          tr.setCodecPreferences([
            ...codecs.filter((c) => /H264/i.test(c.mimeType)),
            ...codecs.filter((c) => !/H264/i.test(c.mimeType)),
          ]);
      }
      conn.ontrack = (e) => {
        video.srcObject = new MediaStream([e.track]);
        video.play().catch(() => stop());
      };
      video.onplaying = () => {
        if (!alive) return;
        started = true;
        window.rtcActive = true;
        last = Date.now();
        window.mirrorUI("WebRTC", true);
        document.body.prepend(video);
      };
      window.rtcZoom = () => {
        if (!started || !alive) return false;
        document.documentElement.classList.toggle("cinema");
        return true;
      };
      video.onclick = window.rtcZoom;
      window.rtcFit = () => {
        scale = (scale + 1) % 3;
        video.style.objectFit = ["contain", "cover", "none"][scale];
      };
      await conn.setLocalDescription(await conn.createOffer());
      for (let i = 0; i < 24 && conn.iceGatheringState !== "complete"; i++)
        await new Promise((r) => setTimeout(r, 50));
      if (!alive) return;
      if (!conn.localDescription.sdp.includes("a=candidate:")) throw Error();
      let msg = signal(conn.localDescription.sdp);
      while (alive) {
        if (
          !msg.live ||
          msg.id !== id ||
          Date.now() - last > 5500 ||
          conn.connectionState === "failed"
        )
          throw Error();
        if (msg.answer && !msg.answer.includes("a=candidate:")) throw Error();
        if (msg.answer && !conn.remoteDescription)
          await conn.setRemoteDescription({ type: "answer", sdp: msg.answer });
        if (started) {
          const stats = await conn.getStats();
          let rtt = "",
            report;
          stats.forEach((s) => {
            if (
              s.type === "candidate-pair" &&
              s.state === "succeeded" &&
              s.currentRoundTripTime != null
            )
              rtt =
                " · RTT " + Math.round(1000 * s.currentRoundTripTime) + " ms";
            if (s.type === "inbound-rtp" && s.kind === "video") report = s;
          });
          if (report) {
            const d = report,
              dt = prev ? Math.max(1, d.timestamp - prev.timestamp) : 1000;
            if (!prev || d.framesDecoded > prev.framesDecoded)
              last = Date.now();
            if (prev && alive)
              window.mirrorUI(
                video.videoWidth +
                  " × " +
                  video.videoHeight +
                  " · " +
                  Math.round(
                    (1000 * (d.framesDecoded - prev.framesDecoded)) / dt,
                  ) +
                  " FPS · " +
                  (
                    (8 * (d.bytesReceived - prev.bytesReceived)) /
                    dt /
                    1000
                  ).toFixed(1) +
                  " Mbps" +
                  rtt,
                true,
              );
            prev = d;
          } else if (video.readyState >= 2) last = Date.now();
        }
        await new Promise((r) => setTimeout(r, started ? 1000 : 290));
        if (alive) msg = signal();
      }
    } catch {
      stop();
    }
  };
}
