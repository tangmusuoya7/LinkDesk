const fs = require("fs"),
  read = (n) => fs.readFileSync("dist/" + n, "utf8");
const script = (n) =>
  "<script>" + read(n).replace(/<\/script/gi, "<\\/script") + "</script>";
const theme =
  "<script>" +
  fs.readFileSync("theme.js", "utf8") +
  "</script><style>" +
  read("panel.css") +
  "</style>";
fs.mkdirSync("../android/assets", { recursive: true });
fs.writeFileSync(
  "../android/assets/display.html",
  '<!doctype html><html><meta charset=utf-8><meta name=viewport content="width=device-width,initial-scale=1,user-scalable=no"><script>window.LDnative=true</script>' +
    theme +
    '<body style="margin:0"><div id=ldpanel></div>' +
    script("panel.js") +
    "</body></html>",
);
fs.writeFileSync(
  "../desktop/index.html",
  fs
    .readFileSync("template.html", "utf8")
    .replace("<!--DEVICES-->", () => fs.readFileSync("devices.js", "utf8"))
    .replace("<!--RTC-->", () => fs.readFileSync("rtc-host.js", "utf8"))
    .replace(
      "<body>",
      () => theme + "<style>" + read("extras.css") + "</style><body>",
    )
    .replace("<!--BUNDLE-->", () => script("panel.js") + script("extras.js")),
);
