import { sha256 } from "@noble/hashes/sha256";
import { bytesToHex } from "@noble/hashes/utils";
const el = (id) => document.getElementById(id);
const wait = (ms) => new Promise((r) => setTimeout(r, ms));
let queue = Promise.resolve();
window.sendFiles = (files) => {
  const { request, to, refresh } = window.transport();
  if (!to && !el("target").hidden) return window.tip("请先选择接收设备");
  queue = queue.then(async () => {
    for (const f of files) {
      let id,
        paused = false,
        cancel = false;
      const progress = el("progress"),
        pause = el("pauseUpload"),
        stop = el("cancelUpload");
      pause.hidden = stop.hidden = false;
      pause.textContent = "暂停";
      pause.onclick = () => {
        paused = !paused;
        pause.textContent = paused ? "继续" : "暂停";
      };
      stop.onclick = () => {
        cancel = true;
        paused = false;
      };
      try {
        progress.textContent = "准备发送 " + f.name;
        id = await (
          await request(
            "start?to=" +
              to +
              "&size=" +
              f.size +
              "&a=" +
              encodeURIComponent(f.name),
          )
        ).json();
        const start = performance.now();
        let pos = 0;
        do {
          while (paused) await wait(120);
          if (cancel) throw Error();
          const chunk = f.slice(pos, pos + 2097152);
          const sum = bytesToHex(
            sha256(new Uint8Array(await chunk.arrayBuffer())),
          );
          for (let retry = 0; ; retry++) {
            if (cancel) throw Error();
            try {
              let n = await (
                await request("chunk?a=" + id + "&pos=" + pos, chunk, {
                  "X-SHA256": sum,
                })
              ).json();
              if (n !== pos + chunk.size) throw Error();
              break;
            } catch (e) {
              if (retry >= 4 || e.message === "507") throw e;
              progress.textContent = "正在重连 · " + f.name;
              await wait(700 * 2 ** retry);
              try {
                if (
                  chunk.size &&
                  (await (await request("offset?a=" + id)).json()) ===
                    pos + chunk.size
                )
                  break;
              } catch {}
            }
          }
          pos += chunk.size;
          const speed = (pos * 1000) / Math.max(1, performance.now() - start);
          progress.textContent =
            f.name +
            " · " +
            ((100 * pos) / Math.max(1, f.size)).toFixed(1) +
            "% · " +
            (speed / 1048576).toFixed(1) +
            " MiB/s · 约 " +
            Math.ceil((f.size - pos) / Math.max(1, speed)) +
            " 秒";
        } while (pos < f.size);
        progress.textContent = "已上传 · " + f.name;
        window.tip("文件已加入传输记录");
        refresh();
      } catch (e) {
        if (id) request("abort?a=" + id).catch(() => {});
        progress.textContent = cancel
          ? "已取消"
          : e.message === "507"
            ? "电脑存储空间不足"
            : "未能完成传输，请检查连接和目录权限";
      } finally {
        pause.hidden = stop.hidden = true;
      }
    }
  });
};
