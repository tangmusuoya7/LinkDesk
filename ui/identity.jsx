import React from "react";
import { Sun, Moon } from "lucide-react";
export function Brand() {
  return (
    <span className="brand">
      <svg width="28" height="28" viewBox="0 0 32 32" fill="currentColor">
        <path d="M7 4h7L9 21h9l-2 7H0zM17 4h8c5 0 8 4 6 11l-2 6c-1 4-4 7-9 7h-1l2-7c1 0 2-1 2-2l2-6c0-1 0-2-2-2h-8z" />
      </svg>
      <span>LinkDesk</span>
    </span>
  );
}
export function Theme() {
  const [dark, setDark] = React.useState(
    document.documentElement.dataset.theme === "dark",
  );
  React.useEffect(() => {
    const change = () =>
      setDark(document.documentElement.dataset.theme === "dark");
    window.addEventListener("appearance", change);
    return () => window.removeEventListener("appearance", change);
  }, []);
  return (
    <button
      className="square"
      aria-label={dark ? "切换浅色" : "切换深色"}
      title={dark ? "切换浅色" : "切换深色"}
      onClick={() => window.appearance(dark ? "light" : "dark", true)}
    >
      {dark ? <Sun size={19} /> : <Moon size={19} />}
    </button>
  );
}
export function Device() {
  return (
    <svg className="device" viewBox="0 0 448 244" aria-hidden="true">
      <defs>
        <linearGradient id="case" x2=".65" y2="1">
          <stop stopColor="#595958" />
          <stop offset=".14" stopColor="#fcfcfc" />
          <stop offset=".3" stopColor="#878987" />
          <stop offset=".71" stopColor="#2b2c2f" />
          <stop offset=".92" stopColor="#e1e2e4" />
          <stop offset="1" stopColor="#414244" />
        </linearGradient>
        <linearGradient id="glassface" x2=".9" y2="1">
          <stop stopColor="#434547" />
          <stop offset=".33" stopColor="#18191c" />
          <stop offset=".75" stopColor="#020305" />
          <stop offset="1" stopColor="#202022" />
        </linearGradient>
        <linearGradient id="wave">
          <stop stopColor="#62656a" />
          <stop offset=".3" stopColor="#f6f6f6" />
          <stop offset=".64" stopColor="#82858c" />
          <stop offset=".8" stopColor="#fff" />
          <stop offset="1" stopColor="#636666" />
        </linearGradient>
        <clipPath id="clip">
          <rect x="48" y="30" width="352" height="166" rx="24" />
        </clipPath>
        <filter id="blur" x="-50%" width="200%" y="-500%" height="1100%">
          <feGaussianBlur stdDeviation="8" />
        </filter>
      </defs>
      <ellipse
        cx="224"
        cy="211"
        rx="152"
        ry="5"
        fill="#000"
        opacity=".26"
        filter="url(#blur)"
      />
      <rect x="39" y="22" width="370" height="185" rx="34" fill="url(#case)" />
      <rect
        x="40"
        y="21"
        width="368"
        height="183"
        rx="33"
        fill="#18191a"
        stroke="url(#case)"
        strokeWidth="2"
      />
      <rect
        x="42"
        y="24"
        width="364"
        height="178"
        rx="31"
        fill="#030304"
        stroke="#656567"
      />
      <rect x="96" y="18" width="55" height="3" rx="1.5" fill="#8d9095" />
      <rect x="165" y="18" width="26" height="3" rx="1.5" fill="#8d9095" />
      <g clipPath="url(#clip)">
        <rect x="48" y="30" width="352" height="166" fill="url(#glassface)" />
        {Array.from({ length: 58 }, (_, i) => (
          <path
            key={i}
            d={`M28 ${100 + i * 2.4} C145 ${-99 + i * 6.3},250 ${310 - i * 5.1},420 ${34 + i * 1.48}`}
            fill="none"
            stroke="url(#wave)"
            strokeWidth={0.64}
            opacity={0.8 - i * 0.008}
          />
        ))}
        <circle cx="59" cy="113" r="5" fill="#060608" stroke="#36383a" />
      </g>
    </svg>
  );
}
