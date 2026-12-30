import "./secure";
import "./send";
import React from "react";
import { createRoot } from "react-dom/client";
import { Toaster, toast } from "sonner";
import { useDropzone } from "react-dropzone";
import { Brand, Theme, Device } from "./identity";
import {
  Laptop,
  ScanLine,
  Settings2,
  Smartphone,
  MonitorUp,
  ArrowRightLeft,
  FolderUp,
  Activity,
  ArrowUpRight,
  Inbox,
  X,
  Monitor,
  Plus,
  Send,
  Camera,
  Radio,
} from "lucide-react";
import "./desk.css";
const icons = {
  Laptop,
  ScanLine,
  Settings2,
  Smartphone,
  MonitorUp,
  ArrowRightLeft,
  FolderUp,
  Activity,
  ArrowUpRight,
  Inbox,
  X,
  Monitor,
  Plus,
  Send,
  Camera,
  Radio,
  Brand,
  Theme,
  Device,
};
document.querySelectorAll("[data-icon]").forEach((d) => {
  const Icon = icons[d.dataset.icon];
  createRoot(d).render(<Icon size={18} strokeWidth={1.7} />);
});
function Upload() {
  const { getRootProps, getInputProps, isDragActive } = useDropzone({
    multiple: true,
    onDrop: (files, rejected) => {
      if (rejected.length) toast.error("部分文件无法读取");
      if (files.length) window.sendFiles(files);
    },
  });
  return (
    <div
      {...getRootProps({
        className: "dropzone" + (isDragActive ? " over" : ""),
      })}
    >
      <input {...getInputProps({ id: "files" })} />
      <FolderUp size={21} strokeWidth={1.6} />
      {isDragActive ? "松开发送" : "选择文件或拖到这里"}
      <small>分块传输 · 自动校验</small>
    </div>
  );
}
createRoot(document.getElementById("drops")).render(<Upload />);
function Notifications() {
  const [theme, set] = React.useState(document.documentElement.dataset.theme);
  React.useEffect(() => {
    window.addEventListener("appearance", () =>
      set(document.documentElement.dataset.theme),
    );
  }, []);
  return (
    <Toaster
      theme={theme}
      position="bottom-center"
      duration={2600}
      closeButton
    />
  );
}
createRoot(document.getElementById("toasts")).render(<Notifications />);
window.tip = (t) => toast(t);
