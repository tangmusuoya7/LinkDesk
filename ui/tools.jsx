import React, { useEffect, useRef, useState } from "react";
import { Brand, Theme } from "./identity";
import {
  ArrowLeft,
  ArrowRightLeft,
  MousePointer2,
  Play,
  SkipBack,
  SkipForward,
  Volume1,
  Volume2,
  VolumeX,
  LockKeyhole,
  Send,
  FolderOpen,
  Inbox,
  Copy,
  Download,
  File,
  Type,
  Pause,
  X,
  ChevronUp,
  ChevronDown,
} from "lucide-react";
const call = (name, ...args) => window.LinkTools[name](...args);
function Key({ name, icon: Icon, label, onClick }) {
  return (
    <button
      className="key"
      aria-label={label}
      title={label}
      onClick={onClick || (() => call("control", name, 0, 0))}
    >
      {Icon ? <Icon size={20} strokeWidth={1.8} /> : label}
    </button>
  );
}
function Remote({ allowed }) {
  const pointers = useRef(new Map()),
    drag = useRef({});
  function start(e) {
    e.currentTarget.setPointerCapture(e.pointerId);
    pointers.current.set(e.pointerId, [e.clientX, e.clientY]);
    drag.current = {
      dist: pointers.current.size > 1 ? 100 : 0,
      wheel: 0,
      start: Date.now(),
    };
  }
  function move(e) {
    const m = pointers.current,
      old = m.get(e.pointerId);
    if (!old) return;
    const dx = e.clientX - old[0],
      dy = e.clientY - old[1],
      d = drag.current;
    m.set(e.pointerId, [e.clientX, e.clientY]);
    d.dist += Math.hypot(dx, dy);
    if (m.size > 1) {
      d.wheel += dy;
      if (Math.abs(d.wheel) > 21) {
        call("control", "scroll", 0, Math.sign(d.wheel) * 120);
        d.wheel = 0;
      }
    } else if (d.dist > 3)
      call("control", "move", Math.round(dx * 2), Math.round(dy * 2));
  }
  function end(e) {
    if (!pointers.current.delete(e.pointerId)) return;
    if (
      e.type === "pointerup" &&
      drag.current.dist < 5 &&
      Date.now() - drag.current.start < 500
    )
      call("control", "left", 0, 0);
  }
  return (
    <section className="remoteView">
      <div
        className="touchField"
        onPointerDown={start}
        onPointerMove={move}
        onPointerUp={end}
        onPointerCancel={end}
      >
        <MousePointer2 size={26} strokeWidth={1.55} />
        <strong>{allowed ? "触控板" : "遥控已关闭"}</strong>
        <span>
          {allowed
            ? "单指移动　·　轻触点击　·　双指滚动"
            : "请在电脑的「设置」中开启「安卓遥控」"}
        </span>
      </div>
      <div className="keyline">
        <div>
          <Key name="left" label="左键" />
          <Key name="right" label="右键" />
        </div>
        <div>
          <Key name="prev" icon={SkipBack} label="上一曲" />
          <Key name="play" icon={Play} label="播放或暂停" />
          <Key name="next" icon={SkipForward} label="下一曲" />
        </div>
        <div>
          <Key name="minus" icon={Volume1} label="降低音量" />
          <Key name="mute" icon={VolumeX} label="静音" />
          <Key name="plus" icon={Volume2} label="提高音量" />
        </div>
        <Key name="lock" icon={LockKeyhole} label="锁屏" />
      </div>
    </section>
  );
}
export default function Tools() {
  const [remote, setRemote] = useState(!!window.remoteTab),
    [state, setState] = useState([[], false]),
    [status, say] = useState(""),
    [busy, working] = useState(false),
    [paused, pause] = useState(false),
    [msg, write] = useState("");
  useEffect(() => {
    window.onTools = (k, v) => {
      if (k === "state") setState(v);
      if (k === "status") say(v);
      if (k === "busy") {
        working(v);
        pause(false);
      }
      if (k === "paste") write(v);
      if (k === "sent") write("");
    };
    call("ready");
  }, []);
  const [items, allowed] = state;
  const change = (v) => {
    if (!busy) {
      setRemote(v);
      call("mode", v);
      say("");
    }
  };
  return (
    <main className="toolPage">
      <header className="ld-nav">
        <Brand />
        <div className="toolTabs">
          <button aria-pressed={!remote} onClick={() => change(false)}>
            <ArrowRightLeft size={17} />
            文件互传
          </button>
          <button aria-pressed={remote} onClick={() => change(true)}>
            <MousePointer2 size={17} />
            控制电脑
          </button>
        </div>
        <div className="ld-controls">
          <Theme />
          <button onClick={() => call("back")}>
            <ArrowLeft size={17} />
            返回
          </button>
        </div>
      </header>
      {remote ? (
        <Remote allowed={allowed} />
      ) : (
        <div className="transferView">
          <section className="composer">
            <h3>
              发送到电脑{" "}
              <button
                className="pasteText"
                disabled={busy}
                onClick={() => call("pasteText")}
              >
                粘贴
              </button>
            </h3>
            <div>
              <textarea
                value={msg}
                onChange={(e) => write(e.target.value)}
                placeholder="输入文字或粘贴链接"
                disabled={busy}
              />
              <button
                className="sendBtn"
                disabled={!msg.trim() || busy}
                aria-label="发送"
                onClick={() => call("sendText", msg)}
              >
                <Send size={18} />
              </button>
            </div>
            {busy ? (
              <div className="inFlight">
                <span>{status}</span>
                <Key
                  label={paused ? "继续" : "暂停"}
                  icon={paused ? Play : Pause}
                  onClick={() => {
                    pause(!paused);
                    call("pause", !paused);
                  }}
                />
                <Key label="取消" icon={X} onClick={() => call("cancel")} />
              </div>
            ) : (
              <button className="chooseFile" onClick={() => call("pick")}>
                <FolderOpen size={20} />
                选择图片或文件
              </button>
            )}
          </section>
          <section className="records">
            <h3>
              传输记录 <span>{items.length || ""}</span>
            </h3>
            {!items.length ? (
              <div className="noRecords">
                <Inbox size={30} strokeWidth={1.4} />
                <strong>暂无传输记录</strong>
                <span>电脑发送时请选择这台安卓设备</span>
              </div>
            ) : (
              <div className="fileList">
                {items.map((i) => (
                  <div key={i.ID}>
                    {i.Name ? <File size={17} /> : <Type size={17} />}
                    <div>
                      <span>{i.Name || i.Text}</span>
                      <small>
                        {i.From}
                        {i.Name
                          ? " · " + (i.Size / 1048576).toFixed(2) + " MiB"
                          : ""}
                      </small>
                    </div>
                    <Key
                      label={i.Name ? "保存" : "复制"}
                      icon={i.Name ? Download : Copy}
                      onClick={() => call("item", i.ID)}
                    />
                  </div>
                ))}
              </div>
            )}
          </section>
        </div>
      )}
      <footer className="ld-foot">
        <span>
          <b />
          加密连接
        </span>
        <span role="status">
          {busy
            ? "传输中"
            : status ||
              (remote
                ? allowed
                  ? "已允许遥控"
                  : "等待电脑授权"
                : "文件按块校验")}
        </span>
      </footer>
    </main>
  );
}
