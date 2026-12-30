import Tools from "./tools"
import "./rtc-client";
import { Brand, Theme, Device } from "./identity";
import {
  ArrowRightLeft,
  MousePointer2,
  Activity,
  ScanLine,
  Settings2,
  MonitorUp,
  Maximize,
  X,
} from "lucide-react";
import React, { useLayoutEffect, useRef, useState, useEffect } from "react";
import { createRoot } from "react-dom/client";
import NumberFlow from "@number-flow/react";
import * as ec from "echarts/core";
import { GaugeChart, LineChart } from "echarts/charts";
import { GridComponent } from "echarts/components";
import { CanvasRenderer } from "echarts/renderers";
import "./panel.css";
ec.use([GaugeChart, LineChart, GridComponent, CanvasRenderer]);
const palette = (k) =>
  getComputedStyle(document.documentElement)
    .getPropertyValue("--" + k)
    .trim();
let white = palette("ink"),
  warn = palette("warn");

const missing = (x) => x == null || x === "" || !Number.isFinite(+x);
function Num({ v, dec = 0 }) {
  return missing(v) ? (
    <span>—</span>
  ) : (
    <NumberFlow
      value={+v}
      locales="en-US"
      format={{
        minimumFractionDigits: dec,
        maximumFractionDigits: dec,
        useGrouping: false,
      }}
      transformTiming={{ duration: 510, easing: "cubic-bezier(.22,.75,.24,1)" }}
    />
  );
}
function instrument(dom, active, color) {
  const radius = Math.min(dom.clientHeight, dom.clientWidth) * 0.45;
  let opt = {
    animation: !matchMedia("(prefers-reduced-motion:reduce)").matches,
    animationDuration: 590,
    animationDurationUpdate: 740,
    animationEasingUpdate: "cubicOut",
    series: [],
  };
  const base = {
    type: "gauge",
    silent: true,
    startAngle: 224,
    endAngle: -44,
    center: ["50%", "52%"],
    min: 0,
    max: 100,
    splitNumber: 10,
    pointer: { show: false },
    detail: { show: false },
    axisLabel: { show: false },
    title: { show: false },
    splitLine: { show: false },
    axisTick: { show: false },
  };
  opt.series = [
    {
      ...base,
      radius: "96%",
      axisLine: { show: false },
      splitLine: {
        show: true,
        distance: 0,
        length: radius * 0.1,
        lineStyle: { color: palette("muted"), width: 1.35 },
      },
      axisTick: {
        show: true,
        distance: 0,
        splitNumber: 8,
        length: radius * 0.041,
        lineStyle: { color: palette("dim"), width: 1 },
      },
    },
    {
      ...base,
      radius: "84%",
      axisLine: {
        lineStyle: { width: radius * 0.043, color: [[1, palette("rule")]] },
      },
      progress: {
        show: true,
        roundCap: true,
        width: radius * 0.043,
        itemStyle: { color },
      },
      data: [{ value: active }],
    },
  ];
  return opt;
}
function Chart({ value, color, line = false, history }) {
  const ref = useRef(),
    chart = useRef();
  const draw = () => {
    const d = ref.current;
    if (!d || !d.clientWidth || !d.clientHeight) return;
    if (!chart.current)
      chart.current = ec.init(d, null, {
        devicePixelRatio: Math.min(2, devicePixelRatio),
      });
    const data = history?.map((x) => (missing(x) ? null : +x));
    let option = line
      ? {
          animation: !matchMedia("(prefers-reduced-motion:reduce)").matches,
          animationDurationUpdate: 820,
          animationEasingUpdate: "cubicInOut",
          grid: { left: 0, right: 1, top: 3, bottom: 0 },
          xAxis: {
            show: false,
            type: "category",
            boundaryGap: false,
            data: data.map((_, i) => i),
          },
          yAxis: { show: false, type: "value", min: 0, max: 100 },
          series: [
            {
              type: "line",
              silent: true,
              data,
              smooth: 0.32,
              showSymbol: false,
              lineStyle: { color, width: 1.65 },
              areaStyle: {
                color: new ec.graphic.LinearGradient(0, 0, 0, 1, [
                  { offset: 0, color: "#999fa956" },
                  { offset: 1, color: "#939aa500" },
                ]),
              },
            },
          ],
        }
      : instrument(d, missing(value) ? 0 : +value, color);
    chart.current.setOption(option);
  };
  const fn = useRef();
  fn.current = draw;
  useLayoutEffect(() => {
    let resize = () => {
      chart.current?.resize();
      fn.current();
    };
    let observer =
      typeof ResizeObserver === "function" ? new ResizeObserver(resize) : null;
    observer?.observe(ref.current);
    window.addEventListener("resize", resize);
    return () => {
      observer?.disconnect();
      window.removeEventListener("resize", resize);
      chart.current?.dispose();
    };
  }, []);
  useLayoutEffect(draw, [value, color, history]);
  return <div ref={ref} className={line ? "ld-line" : "ld-arc"} />;
}
function Dial({ label, value }) {
  return (
    <div className="ld-dial">
      <Chart value={value} color={white} />
      <div>
        <small>{label}</small>
        <div className="ld-digit">
          <Num v={value} />
          <em>%</em>
        </div>
      </div>
    </div>
  );
}
function Plot({ title, value, units, history, color = white, dec = 0 }) {
  return (
    <div className="ld-plot">
      <div className="ld-row">
        <small>{title}</small>
        <div style={{ color }}>
          <Num v={value} dec={dec} />
          <em>{units}</em>
        </div>
      </div>
      <Chart color={color} history={history} line />
    </div>
  );
}
const values = [
  ["fps", "前台帧率", "FPS"],
  ["low1", "1% Low", "FPS"],
  ["frameMs", "平均帧时间", "ms", 2],
  ["temp", "GPU 温度", "°C"],
  ["gpuMHz", "GPU 频率", "MHz"],
  ["vramMHz", "显存频率", "MHz"],
  ["watts", "GPU 功耗", "W", 2],
  ["load", "GPU 负载", "%"],
  ["used", "显存占用", "GiB", 1],
  ["bus", "显存控制器", "%"],
  ["fan", "风扇占比", "%"],
  ["rpm", "风扇转速", "RPM"],
  ["cpuMHz", "CPU 频率", "MHz"],
  ["cpu", "CPU 负载", "%"],
  ["cpuTemp", "CPU 温度", "°C", 1],
  ["cpuW", "CPU 功耗", "W", 1],
  ["ramGB", "已用内存", "GiB", 1],
  ["ram", "内存占用", "%"],
  ["volts", "GPU 电压", "V", 3],
  ["limit", "GPU 功耗上限", "W"],
  ["enc", "视频编码", "%"],
  ["dec", "视频解码", "%"],
  ["smMHz", "SM 频率", "MHz"],
];
function coreKeys(s){return Object.keys(s).filter(k=>/^core[0-9]+$/.test(k)).sort((a,b)=>Number(a.slice(4))-Number(b.slice(4)))}
function Detail({ s }) {
  const [tab, pick] = useState("now");
  return (
    <div className="readings">
      <div className="subnav">
        <small>
          {s.threads ? s.threads + " 线程　" : ""}
          {s.ramTotal ? "内存 " + s.ramTotal + " GiB　" : ""}
          {s.total ? "显存 " + s.total + " GiB　" : ""}
          {s.pcie && s.lanes ? "PCIe " + s.pcie + ".0 ×" + s.lanes : ""}
        </small>
        <div>
          {[
            ["now", "当前"],
            ["avg", "平均"],
            ["peak", "峰值"],
          ].map(([id, text]) => (
            <button key={id} aria-pressed={tab === id} onClick={() => pick(id)}>
              {text}
            </button>
          ))}
        </div>
      </div>
      <div className="stats-grid">
        {[...values,...coreKeys(s).map(k=>[k,"CPU 核心 "+(Number(k.slice(4))+1),"°C",1])].map(([k, title, unit, dec = 0]) => {
          let rec = s.summary[k],
            val =
              tab === "now"
                ? s[k]
                : !rec
                  ? null
                  : tab === "peak"
                    ? rec.max
                    : rec.sum / rec.n;
          return (
            <div key={k} className="stat">
              <small>{title}</small>
              <div
                style={{
                  color:
                    (k === "temp" || k === "cpuTemp") && val >= 85
                      ? warn
                      : white,
                }}
              >
                {missing(val) ? "—" : Number(val).toFixed(dec)}
                <em>{unit}</em>
              </div>
            </div>
          );
        })}
      </div>
      <p>
        {s.fpsSource || s.fpsStatus} · {s.sensorStatus || "扩展传感器未开启"}
        <br />
        {s.missing}
      </p>
      <p>
        平均与峰值只统计本次面板打开期间的有效采样。1% Low 取近 10 秒最慢 1%
        帧的平均耗时换算，至少需要 100 帧。
      </p>
    </div>
  );
}
function Top({
  model,
  mirrored = false,
  toggle,
  details,
  zoom = false,
  initial = false,
}) {
  const native = !!window.LDnative;
  const go = (action) => {
    if (native) location.href = "linkdesk://" + action;
    else document.getElementById(action).click();
  };
  const label = native ? (mirrored ? "性能面板" : "窗口镜像") : "全屏";
  return (
    <div className="ld-nav">
      <Brand />
      <div className="ld-model">{model}</div>
      <div className="ld-controls">
        {toggle && (
          <button onClick={toggle}>{details ? "概览" : "详情"}</button>
        )}
        {zoom && native && window.rtcActive && (
          <button onClick={() => window.rtcFit?.()}>比例</button>
        )}
        {zoom && native && (
          <button
            onClick={() => {
              if (!window.rtcZoom?.()) go("zoom");
            }}
            aria-label="全屏"
          >
            <Maximize size={17} />
          </button>
        )}
        {native && !initial && !mirrored && (
          <>
            <button aria-label="文件互传" onClick={() => go("files")}>
              <ArrowRightLeft size={18} />
            </button>
            <button aria-label="控制电脑" onClick={() => go("remote")}>
              <MousePointer2 size={18} />
            </button>
          </>
        )}
        <Theme />
        {!initial && (
          <button
            className="act"
            aria-label={label}
            onClick={() => go(mirrored && native ? "stats" : "full")}
          >
            {native ? (
              mirrored ? (
                <Activity size={18} />
              ) : (
                <MonitorUp size={18} />
              )
            ) : (
              <Maximize size={17} />
            )}
            <span>{label}</span>
          </button>
        )}
        <button
          className="act"
          aria-label={native ? "连接设置" : "返回"}
          onClick={() => go("leave")}
        >
          {native ? <Settings2 size={18} /> : <X size={19} />}
          <span>{native ? "连接设置" : "返回"}</span>
        </button>
      </div>
    </div>
  );
}
function Mirror({ info }) {
  const { status, live } = info,
    waiting = status === "waiting";
  return (
    <div className={"ld-panel mirror-view" + (live ? " playing" : "")}>
      <Top mirrored zoom={live} model={live ? status : "窗口镜像"} />
      {live ? (
        <div
          className="videoArea"
          onClick={() => {
            if (window.LDnative) {
              if (!window.rtcZoom?.()) location.href = "linkdesk://zoom";
            } else document.getElementById("full").click();
          }}
        />
      ) : (
        <div className="mirror-empty">
          <div className="line-art">
            <MonitorUp size={64} strokeWidth={1.05} />
          </div>
          <h1>{waiting ? "等待电脑共享窗口" : status}</h1>
          <p>
            {waiting
              ? "在电脑端点击「共享窗口」，选择要显示的窗口或标签页。"
              : "连接恢复后，画面将自动显示。"}
          </p>
        </div>
      )}
      <div className="ld-foot">
        <span>
          <b />
          {live ? "正在镜像" : waiting ? "已连接" : "连接状态"}
        </span>
        <span>{live ? "轻触画面切换全屏" : "窗口镜像"}</span>
        <span>{window.LDnative ? "加密连接" : "网页客户端"}</span>
      </div>
    </div>
  );
}
function Panel() {
  const [mirror, cast] = useState(null);
  useLayoutEffect(() => {
    window.mirrorUI = (status, live) => {
      cast({ status, live });
      set(null);
    };
  }, []);
  useLayoutEffect(() => {
    document
      .getElementById("ldpanel")
      .classList.toggle("see-through", !!mirror?.live);
  }, [mirror]);

  const [details, more] = useState(false);
  const [theme, change] = useState(document.documentElement.dataset.theme),
    [welcome, start] = useState("");
  useLayoutEffect(() => {
    const fn = () => {
      white = palette("ink");
      warn = palette("warn");
      change(document.documentElement.dataset.theme);
    };
    window.addEventListener("appearance", fn);
    window.startPanel = (t) => {
      cast(null);
      set(null);
      start(t);
    };
    return () => window.removeEventListener("appearance", fn);
  }, []);

  const [state, set] = useState(null);
  const [shift, move] = useState(0);
  useLayoutEffect(() => {
    window.paint = (v) => {
      cast(null);
      set((old) => {
        let [cpu, ram] = (v.system || "").match(/\d+(?=%)/g) || [];
        let used =
          missing(v.used) || !+v.total ? null : (100 * v.used) / v.total;
        let history = [
          v.temp,
          used,
          ram,
          missing(v.watts) ? null : Math.min(100, (v.watts * 100) / 160),
        ].map((x, i) => [
          ...(old?.history[i] || Array(48).fill(null)).slice(1),
          x,
        ]);
        const now = { ...v, cpu, ram },
          summary = { ...old?.summary };
        for (let [k] of [...values,...coreKeys(now).map(k=>[k])])
          if (!missing(now[k])) {
            const x = +now[k],
              prev = summary[k] || { n: 0, sum: 0, max: -Infinity };
            summary[k] = {
              n: prev.n + 1,
              sum: prev.sum + x,
              max: Math.max(x, prev.max),
            };
          }
        return { ...now, history, summary };
      });
    };
    window.ldReset = () => {
      cast(null);
      set(null);
    };
  }, []);
  useEffect(() => {
    let t = setInterval(() => move((i) => (i + 1) % 4), 45000);
    return () => clearInterval(t);
  }, []);
  if (mirror) return <Mirror info={mirror} />;
  if (!state)
    return window.LDnative ? (
      <div className="ld-welcome">
        <Top initial />
        <div className="ld-start">
          <div>
            <h1>连接你的电脑</h1>
            <p>
              {welcome && welcome !== "准备配对"
                ? welcome
                : "在电脑端打开 LinkDesk，点击「连接设备」，然后扫描安卓客户端二维码。"}
            </p>
            <button onClick={() => (location.href = "linkdesk://scan")}>
              <ScanLine size={18} />
              扫码配对
            </button>
          </div>
          <Device />
        </div>
      </div>
    ) : null;
  const s = state,
    hasFPS = !missing(s.fps),
    hot = +s.temp >= 85;
  const act = (name) => {
    if (window.LDnative) location.href = "linkdesk://" + name;
    else document.getElementById(name).click();
  };
  return (
    <div
      className="ld-panel"
      style={{
        transform:
          "translate(" +
          [0, 2, 0, -2][shift] +
          "px," +
          [0, -2, 2, 0][shift] +
          "px)",
      }}
    >
      <Top
        model={s.gpu || "未读到 NVIDIA 显卡"}
        toggle={() => more(!details)}
        details={details}
      />
      {details ? (
        <Detail s={s} />
      ) : (
        <>
          <div className="ld-main">
            <Dial label="GPU 负载" value={s.load} />
            <div className="ld-focus">
              <small>{hasFPS ? "前台帧率" : "显卡温度"}</small>
              <div
                className="ld-big"
                style={{ color: !hasFPS && hot ? warn : white }}
              >
                <Num v={hasFPS ? s.fps : s.temp} />
              </div>
              <div className="ld-unit">{hasFPS ? "FPS" : "°C"}</div>
            </div>
            <Dial label="CPU 负载" value={s.cpu} />
          </div>
          <div className="ld-plots">
            {!hasFPS && !missing(s.watts) ? (
              <Plot
                title="GPU 功耗"
                value={s.watts}
                units="W"
                history={s.history[3]}
              />
            ) : (
              <Plot
                title="GPU 温度"
                value={s.temp}
                units="°C"
                history={s.history[0]}
                color={hot ? warn : white}
              />
            )}
            <Plot
              title="显存"
              value={s.used}
              dec={1}
              units={s.total ? "/ " + s.total + " GiB" : "GiB"}
              history={s.history[1]}
            />
            <Plot
              title="系统内存"
              value={s.ram}
              units="%"
              history={s.history[2]}
            />
          </div>
          <div className="ld-foot">
            <span>
              <b></b>实时监控
            </span>
            <span>
              {hasFPS
                ? (s.fpsSource || "RTSS") +
                  (s.low1 ? "  ·  1% Low " + s.low1 : "") +
                  (s.frameMs ? "  ·  " + s.frameMs + " ms" : "")
                : s.fpsStatus || "等待前台画面"}
            </span>
            <span>
              {!hasFPS && !missing(s.watts) ? (
                "最近 48 次采样"
              ) : (
                <>
                  GPU 功耗　
                  <Num v={s.watts} /> W
                </>
              )}
            </span>
          </div>
        </>
      )}{" "}
    </div>
  );
}
createRoot(document.getElementById("ldpanel")).render(window.LinkTools?<Tools/>:<Panel/>);
