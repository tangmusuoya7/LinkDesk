import nacl from "tweetnacl";
const enc = new TextEncoder();
const unpack = (s) =>
  Uint8Array.from(atob(s.replace(/-/g, "+").replace(/_/g, "/")), (c) =>
    c.charCodeAt(0),
  );
const seq = () => Number(sessionStorage.ldSeq || 0) + 1;
async function send(id, secret, path, body, headers = {}, signal) {
  const content =
    body instanceof Blob
      ? new Uint8Array(await body.arrayBuffer())
      : body instanceof Uint8Array
        ? body
        : enc.encode(body ?? "");
  const n = seq();
  sessionStorage.ldSeq = String(n);
  const meta = enc.encode(
    JSON.stringify({ Path: path, Hash: headers["X-SHA256"] || "", Seq: n }) +
      "\n",
  );
  const msg = new Uint8Array(meta.length + content.length);
  msg.set(meta);
  msg.set(content, meta.length);
  const nonce = nacl.randomBytes(24);
  nonce[0] &= 127;
  const res = await fetch("/box", {
    method: "POST",
    headers: { "X-Session": id },
    body: new Blob([nonce, nacl.secretbox(msg, nonce, secret)]),
    signal,
  });
  if (!res.ok) throw Error(String(res.status));
  if (path === "frames") {
    let expected = 0;
    res.openFrame = (frame) => {
      const decoded = nacl.secretbox.open(
        frame.subarray(24),
        frame.subarray(0, 24),
        secret,
      );
      if (
        !decoded ||
        decoded.length < 28 ||
        !nacl.verify(decoded.subarray(0, 24), nonce) ||
        new DataView(decoded.buffer, decoded.byteOffset).getUint32(24) !==
          expected++
      )
        throw Error();
      return decoded.subarray(28);
    };
    return res;
  }
  nonce[0] |= 128;
  const data = nacl.secretbox.open(
    new Uint8Array(await res.arrayBuffer()),
    nonce,
    secret,
  );
  if (!data || data.length < 2) throw Error("invalid response");
  const status = data[0] * 256 + data[1];
  if (status >= 400) throw Error(String(status));
  return new Response(status === 204 ? null : data.slice(2), { status });
}
window.webRequest = async (key, path, body, headers, signal) => {
  const [, id, s] = key.split(".");
  return send(id, unpack(s), path, body, headers, signal);
};
window.joinBrowser = async (key) => {
  const secret = nacl.randomBytes(32);
  const id = await (await window.webRequest(key, "join", secret)).json();
  return "web." + id + "." + btoa(String.fromCharCode(...secret));
};
window.getFile = async (v, request, tip) => {
  const parts = [];
  let dest;
  try {
    if (window.showSaveFilePicker)
      dest = await (
        await window.showSaveFilePicker({ suggestedName: v.Name })
      ).createWritable();
    else if (
      v.Size > 128 * 1024 * 1024 &&
      !confirm(
        "当前浏览器需要先在内存中保存整个文件。大文件可能导致页面退出，继续下载？",
      )
    )
      return;
    for (let pos = 0; pos < v.Size;) {
      const b = await (
        await request("read?a=" + v.ID + "&pos=" + pos)
      ).arrayBuffer();
      if (!b.byteLength) throw Error();
      if (dest) await dest.write(b);
      else parts.push(b);
      pos += b.byteLength;
    }
    if (dest) await dest.close();
    else {
      const a = document.createElement("a");
      a.href = URL.createObjectURL(
        new Blob(parts, { type: "application/octet-stream" }),
      );
      a.download = v.Name;
      document.body.append(a);
      a.click();
      a.remove();
      setTimeout(() => URL.revokeObjectURL(a.href), 60000);
    }
  } catch (e) {
    await dest?.abort().catch(() => {});
    if (e.name !== "AbortError") tip("下载中断，请重新下载");
  }
};
