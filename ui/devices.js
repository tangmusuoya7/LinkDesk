let previousList = "",
  seenRequest = "";
async function manage(a, id = "") {
  await api("devices?a=" + a + "&id=" + encodeURIComponent(id));
  poll();
}
function refreshDevices(info) {
  const list = info.devices.sort((a, b) => a.ID.localeCompare(b.ID));
  const req = info.waiting;
  if (req && req.ID !== seenRequest) {
    seenRequest = req.ID;
    const yes = confirm(
      req.Name +
        " · " +
        req.Address +
        " 请求连接。\n允许查看电脑性能、接收共享画面和互传文件？请确认是刚刚扫码的设备。" +
        (req.Name === "Android" ? "\n将替换之前的安卓配对。" : ""),
    );
    manage(yes ? "accept" : "reject", req.ID);
    if ($("pairbox").open) $("pairbox").dataset.answered = "yes";
    if ($("pairbox").open) $("pairbox").close();
  }
  const stamp = JSON.stringify([
    list,
    info.linked,
    info.model,
    info.online,
    info.appControl,
  ]);
  if (stamp === previousList) return;
  previousList = stamp;
  const target = $("target"),
    old = target.value;
  const options = [new Option("选择接收设备", "")];
  const box = $("devices");
  box.replaceChildren();
  const all = info.linked
    ? [
        { Name: info.model || "Android", ID: "app", Online: info.online },
        ...list,
      ]
    : list;
  $("connections").textContent =
    all.filter((d) => d.Online).length + " 台在线 / 共 " + all.length + " 台";
  if (!all.length)
    box.append(
      el("small", "暂无设备。点击上方「连接设备」，扫码后在电脑上确认。"),
    );
  for (const d of all) {
    const app = d.ID === "app",
      control = app ? info.appControl : d.Control;
    const label = d.Name + (d.Online ? "" : " · 离线");
    options.push(new Option(label, d.ID));
    const row = el("div", "", "pref"),
      desc = el("div", d.Name);
    desc.append(
      el(
        "p",
        (d.Online ? "在线" : "离线") +
          "  ·  " +
          (app ? "Android · TLS" : "浏览器 · 内容加密") +
          (control ? "  ·  遥控已开启" : ""),
      ),
    );
    row.append(desc);
    row.append(
      btn("发送文件", () => {
        target.value = d.ID;
        navigate("transfer");
      }),
    );
    row.append(
      btn(control ? "关闭遥控" : "允许遥控", async () => {
        if (!control && !confirm("允许 " + d.Name + " 控制鼠标、媒体与锁屏？"))
          return;
        if (app) {
          await api("enable?to=app&a=" + (control ? "off" : "on"));
          poll();
        } else manage(control ? "deny" : "allow", d.ID);
      }),
    );
    row.append(
      btn("移除", () => {
        if (
          confirm(
            "断开 " + d.Name + " 并清除该设备的互传列表？已保存文件不受影响。",
          )
        )
          manage("remove", d.ID);
      }),
    );
    box.append(row);
  }
  target.replaceChildren(...options);
  target.value = all.some((x) => x.ID === old)
    ? old
    : !old && all.length === 1 && !$("msg").value
      ? all[0].ID
      : "";
}
async function boot() {
  if (key.startsWith("join.")) {
    $("login").hidden = false;
    $("login").textContent = "请在电脑上确认连接 · 55 秒内有效";
    try {
      key = await window.joinBrowser(key);
      sessionStorage.ld = key;
    } catch {
      $("login").textContent = "配对未完成，请在电脑上刷新二维码后重新扫码";
      return;
    }
  }
  poll();
  setInterval(poll, 1800);
}
