package app.linkdesk.panel;

import android.app.*;
import android.content.*;
import android.content.pm.PackageManager;
import android.graphics.*;
import android.hardware.Camera;
import android.os.*;
import android.view.*;
import android.webkit.*;
import android.widget.*;
import com.google.zxing.*;
import com.google.zxing.common.HybridBinarizer;
import com.google.zxing.qrcode.QRCodeReader;
import java.nio.charset.StandardCharsets;
import java.util.*;
import java.util.concurrent.*;
import java.util.regex.*;
import org.json.*;

public class Main extends Activity {
  final ExecutorService pool = Executors.newSingleThreadExecutor();
  Handler ui;
  SharedPreferences prefs;
  Dashboard board;
  String status = "";
  String address = "", pin = "", key = "";
  volatile int epoch = 0;
  boolean active, mirror = false, scanning = false, full = false;
  Camera camera;
  volatile Client client;
  volatile int rtcGeneration = -1;
  int tried = -1;
  Bitmap frame;
  FrameLayout home;
  WebView display;
  boolean overlay = false;
  String mirrorDrawn = "";

  void displayMirror() {
    if (display == null || !active || scanning || !mirror || key.isEmpty() || full) return;
    String message = frame == null && status.equals("请在电脑点击「共享窗口」") ? "waiting" : status;
    if (message.equals(mirrorDrawn) && overlay) return;
    int i = epoch;
    display.evaluateJavascript(
        "(function(){if(!window.mirrorUI)return false;window.mirrorUI("
            + JSONObject.quote(message)
            + ","
            + (frame != null)
            + ");return true})()",
        ok -> {
          if (rtcGeneration == i
              || i != epoch
              || !active
              || !mirror
              || full
              || scanning
              || !"true".equals(ok)) return;
          mirrorDrawn = message;
          overlay = true;
          display.setVisibility(View.VISIBLE);
          board.setVisibility(View.VISIBLE);
          board.invalidate();
        });
  }

  void setFull(boolean value) {
    full = value;
    board.invalidate();
    if (display != null && overlay) {
      display.setVisibility(full ? View.INVISIBLE : View.VISIBLE);
      if (!full) displayMirror();
    }
  }

  String theme() {
    boolean night = (getResources().getConfiguration().uiMode & 48) == 32;
    return prefs.getString("theme", night ? "dark" : "light");
  }

  AlertDialog.Builder menuBuilder() {
    return new AlertDialog.Builder(
        this,
        theme().equals("dark")
            ? android.R.style.Theme_Material_Dialog_Alert
            : android.R.style.Theme_Material_Light_Dialog_Alert);
  }

  JSONObject latest;

  void pairingPage() {
    if (mirror && !key.isEmpty()) {
      if (rtcGeneration != epoch) displayMirror();
      return;
    }
    if (display == null || scanning || !active || status.equals("已连接")) return;
    int gen = epoch;
    display.evaluateJavascript(
        "(function(){if(!window.startPanel)return false;window.startPanel("
            + JSONObject.quote(status)
            + ");return true})()",
        ok -> {
          if (active && gen == epoch && !scanning && !status.equals("已连接") && "true".equals(ok)) {
            display.setVisibility(View.VISIBLE);
            board.setVisibility(View.INVISIBLE);
          }
        });
  }

  public class VideoBridge {
    @JavascriptInterface
    public String signal(int gen, String id, String s) {
      if (epoch != gen
          || rtcGeneration != gen
          || id == null
          || !id.matches("[a-f0-9]{24}")
          || s == null
          || s.length() > 96000) return "{}";
      try {
        javax.net.ssl.HttpsURLConnection x = client.open("rtc?id=" + id);
        try {
          if (!s.isEmpty()) {
            byte[] b = s.getBytes("UTF-8");
            x.setDoOutput(true);
            x.setFixedLengthStreamingMode(b.length);
            try (java.io.OutputStream out = x.getOutputStream()) {
              out.write(b);
            }
          }
          if (x.getResponseCode() != 200) return "{}";
          try (java.io.BufferedReader in =
              new java.io.BufferedReader(new java.io.InputStreamReader(x.getInputStream()))) {
            return in.readLine();
          }
        } finally {
          x.disconnect();
        }
      } catch (Exception e) {
        return "{}";
      }
    }

    @JavascriptInterface
    public void fallback(int g) {
      ui.post(() -> fallbackVideo(g));
    }
  }

  void fallbackVideo(int i) {
    if (i != epoch || rtcGeneration != i) return;
    rtcGeneration = -1;
    overlay = false;
    mirrorDrawn = "";
    poll(i);
  }

  void installPanel() {
    home = new FrameLayout(this);
    home.addView(board);
    try {
      display = new WebView(this);
      display.setBackgroundColor(Color.TRANSPARENT);
      WebSettings web = display.getSettings();
      web.setJavaScriptEnabled(true);
      display.addJavascriptInterface(new VideoBridge(), "LinkVideo");
      web.setAllowContentAccess(false);
      web.setAllowFileAccess(false);
      web.setBlockNetworkLoads(true);
      display.setWebViewClient(
          new WebViewClient() {
            @Override
            public void onPageFinished(WebView v, String url) {
              if (latest != null && !mirror) updatePanel(latest);
              else pairingPage();
            }

            @Override
            public boolean shouldOverrideUrlLoading(WebView v, WebResourceRequest req) {
              String u = req.getUrl().toString();
              if (!active || scanning || !req.isForMainFrame()) return true;
              if (u.equals("linkdesk://leave")) settings();
              if (u.equals("linkdesk://files") || u.equals("linkdesk://remote"))
                startActivity(
                    new Intent(Main.this, Tools.class).putExtra("remote", u.endsWith("remote")));
              if (u.equals("linkdesk://stats")) {
                mirror = false;
                prefs.edit().putBoolean("mirror", false).apply();
                connect();
              }
              if (u.equals("linkdesk://zoom") && mirror && frame != null) setFull(!full);
              if (u.equals("linkdesk://scan")) scan();
              if (u.equals("linkdesk://dark") || u.equals("linkdesk://light")) {
                prefs.edit().putString("theme", req.getUrl().getHost()).apply();
              }
              if (u.equals("linkdesk://full")) {
                mirror = true;
                prefs.edit().putBoolean("mirror", true).apply();
                connect();
              }
              return true;
            }
          });
      display.setVisibility(View.INVISIBLE);
      home.addView(display);
      try (java.io.InputStream in = getAssets().open("display.html");
          java.io.ByteArrayOutputStream out = new java.io.ByteArrayOutputStream()) {
        byte[] buf = new byte[16384];
        int n;
        while ((n = in.read(buf)) > 0) out.write(buf, 0, n);
        display.loadDataWithBaseURL(
            "https://panel.invalid/",
            out.toString("UTF-8").replace("appearance(initial)", "appearance('" + theme() + "')"),
            "text/html",
            "UTF-8",
            null);
      }
    } catch (Exception e) {
      if (display != null) home.removeView(display);
      display = null;
    }
  }

  void updatePanel(JSONObject obj) {
    latest = obj;
    if (display == null) return;
    int generation = epoch;
    display.evaluateJavascript(
        "(function(){if(!window.paint)return false;window.paint("
            + obj.toString()
            + ");return true})()",
        ok -> {
          if (epoch == generation && active && !scanning && !mirror && "true".equals(ok)) {
            display.setVisibility(View.VISIBLE);
            board.setVisibility(View.INVISIBLE);
          }
        });
  }

  void hidePanel() {
    rtcGeneration = -1;
    if (display != null) display.evaluateJavascript("window.quitRtc&&window.quitRtc()", null);
    latest = null;
    overlay = false;
    mirrorDrawn = "";
    home.setBackgroundColor(theme().equals("dark") ? Color.BLACK : 0xfffafaf9);
    board.setVisibility(display == null ? View.VISIBLE : View.INVISIBLE);
    final int g = epoch;
    ui.postDelayed(
        () -> {
          if (g == epoch
              && active
              && !scanning
              && display != null
              && display.getVisibility() != View.VISIBLE) board.setVisibility(View.VISIBLE);
        },
        4800);
    if (display != null) {
      display.setVisibility(View.INVISIBLE);
      display.evaluateJavascript("window.ldReset&&window.ldReset()", null);
    }
  }

  public void onCreate(Bundle b) {
    super.onCreate(b);
    ui = new Handler(Looper.getMainLooper());
    prefs = getSharedPreferences("panel", MODE_PRIVATE);
    address = prefs.getString("ip", "");
    pin = prefs.getString("pin", "");
    key = prefs.getString("key", "");
    mirror = prefs.getBoolean("mirror", false);
    board = new Dashboard(this);
    installPanel();
    setContentView(home);
    getWindow().getDecorView().setSystemUiVisibility(5894);
  }

  public void onWindowFocusChanged(boolean focused) {
    super.onWindowFocusChanged(focused);
    if (focused) getWindow().getDecorView().setSystemUiVisibility(5894);
  }

  public void onResume() {
    super.onResume();
    if (display != null)
      display.evaluateJavascript("window.appearance&&window.appearance('" + theme() + "')", null);
    active = true;
    if (!scanning) connect();
  }

  public void onPause() {
    super.onPause();
    active = false;
    epoch++;
    hidePanel();
    stopCam();
    scanning = false;
    setContentView(home);
    frame = null;
    getWindow().clearFlags(128);
  }

  public void onDestroy() {
    if (display != null) {
      home.removeView(display);
      display.destroy();
    }
    pool.shutdownNow();
    super.onDestroy();
  }

  void show(String s) {
    status = s;
    board.invalidate();
    if (!s.equals("已连接")) pairingPage();
  }

  void connect() {
    epoch++;
    frame = null;
    full = false;
    client = null;
    board.clear();
    hidePanel();
    getWindow().clearFlags(128);
    if (key.isEmpty()) {
      mirror = false;
      show("准备配对");
      return;
    }
    try {
      client = new Client(address, pin, key);
      show("正在连接");
      poll(epoch);
    } catch (Exception e) {
      show("地址无效，请重新配对");
    }
  }

  int received = 0;
  long measured = 0;
  String fpsLabel = "";

  void streamVideo(Client c, int i) throws Exception {
    final java.util.concurrent.atomic.AtomicBoolean pending =
        new java.util.concurrent.atomic.AtomicBoolean();
    final long opened = SystemClock.elapsedRealtime();
    c.frames(
        (data, n) -> {
          if (i != epoch) return false;
          if (!pending.compareAndSet(false, true)) return true;
          BitmapFactory.Options opt = new BitmapFactory.Options();
          opt.inJustDecodeBounds = true;
          BitmapFactory.decodeByteArray(data, 0, n, opt);
          if (opt.outWidth < 1
              || opt.outHeight < 1
              || opt.outWidth > 2560
              || opt.outHeight > 1440) {
            pending.set(false);
            return false;
          }
          opt.inJustDecodeBounds = false;
          Bitmap bmp = BitmapFactory.decodeByteArray(data, 0, n, opt);
          if (bmp == null) {
            pending.set(false);
            return true;
          }
          ui.post(
              () -> {
                pending.set(false);
                if (epoch != i) return;
                long now = SystemClock.elapsedRealtime();
                if (frame == null) {
                  received = 0;
                  measured = now;
                  fpsLabel = "";
                  getWindow().addFlags(128);
                }
                frame = bmp;
                received++;
                if (now - measured >= 1000) {
                  fpsLabel = " · " + Math.round(1000f * received / (now - measured)) + " FPS";
                  received = 0;
                  measured = now;
                }
                status = bmp.getWidth() + " × " + bmp.getHeight() + fpsLabel;
                displayMirror();
                board.postInvalidateOnAnimation();
              });
          return i == epoch && SystemClock.elapsedRealtime() - opened < 60000;
        });
    ui.post(
        () -> {
          if (i != epoch) return;
          if (SystemClock.elapsedRealtime() - opened < 59000) {
            frame = null;
            full = false;
            show("请在电脑点击「共享窗口」");
          }
          if (frame == null) tried = -1;
          ui.postDelayed(() -> poll(i), frame == null ? 1300 : 1);
        });
  }

  long nextDiscovery;
  void poll(int i) {
    if (!active || epoch != i) return;
    final Client c = client;
    final boolean stream = mirror;
    if (stream && display != null && tried != i) {
      tried = i;
      pool.execute(
          () -> {
            boolean live = false;
            try {
              live = Boolean.parseBoolean(new String(c.get("live"), "UTF-8").trim());
            } catch (Exception ignored) {
            }
            final boolean start = live;
            ui.post(
                () -> {
                  if (i != epoch || !active) return;
                  if (!start) {
                    show("请在电脑点击「共享窗口」");
                    tried = -1;
                    ui.postDelayed(() -> poll(i), 1100);
                    return;
                  }
                  rtcGeneration = i;
                  getWindow().addFlags(128);
                  display.setVisibility(View.VISIBLE);
                  board.setVisibility(View.INVISIBLE);
                  display.evaluateJavascript(
                      "(function(){if(!window.tryRtc||!window.RTCPeerConnection)return"
                          + " false;window.mirrorUI('正在连接',false);window.tryRtc("
                          + i
                          + ").catch(()=>LinkVideo.fallback("
                          + i
                          + "));return true})()",
                      ok -> {
                        if (!"true".equals(ok)) fallbackVideo(i);
                      });
                });
          });
      return;
    }
    pool.execute(
        () -> {
          try {
            BatteryManager battery = (BatteryManager) getSystemService(BATTERY_SERVICE);
            c.percent = battery.getIntProperty(BatteryManager.BATTERY_PROPERTY_CAPACITY);
            if (stream) {
              streamVideo(c, i);
              return;
            }
            JSONObject obj = new JSONObject(new String(c.get("monitor"), StandardCharsets.UTF_8));
            ui.post(
                () -> {
                  if (epoch != i) return;
                  getWindow().addFlags(128);
                  frame = null;
                  board.update(obj);
                  updatePanel(obj);
                  show("已连接");
                  ui.postDelayed(() -> poll(i), 1100);
                });
          } catch (Exception e) {
            if (!(e instanceof Client.Denied) && SystemClock.elapsedRealtime()>=nextDiscovery) {
              nextDiscovery=SystemClock.elapsedRealtime()+20000;
              final String found=Discovery.find(c);
              if(found!=null){
                ui.post(()->{
                  if(epoch!=i || !active)return;
                  address=found;
                  prefs.edit().putString("ip",address).apply();
                  connect();
                });
                return;
              }
            }
            ui.post(
                () -> {
                  if (i != epoch) return;
                  frame = null;
                  full = false;
                  board.clear();
                  hidePanel();
                  getWindow().clearFlags(128);
                  if (e instanceof Client.Denied) {
                    show("配对失效，请重新扫码");
                    return;
                  }
                  if (e instanceof javax.net.ssl.SSLHandshakeException) {
                    show("无法验证电脑，请核对地址后重新扫码");
                    return;
                  }
                  show("断开 · 3 秒后重连");
                  ui.postDelayed(() -> poll(i), 3000);
                });
          }
        });
  }

  void forget() {
    epoch++;
    address = pin = key = "";
    prefs.edit().clear().apply();
    mirror = false;
    connect();
  }

  void settings() {
    String[] menu =
        key.isEmpty()
            ? new String[] {"扫码配对", "USB 连接说明"}
            : new String[] {"重新扫码", "修改电脑 IP", "USB 连接说明", "忘记这台电脑", "文件互传", "控制电脑"};
    menuBuilder()
        .setTitle("LinkDesk   /   连接")
        .setItems(
            menu,
            (d, i) -> {
              if (i == 0) {
                scan();
                return;
              }
              if (menu[i].startsWith("USB")) {
                menuBuilder()
                    .setMessage(
                        "使用数据线连接电脑，在手机设置开启 USB 网络共享。电脑点击「安卓客户端」，扫描 USB 网卡对应的二维码。电脑可能使用手机流量。")
                    .setPositiveButton("知道了", null)
                    .show();
                return;
              }
              if (i == 3) {
                forget();
                return;
              }
              if (i >= 4) {
                startActivity(new Intent(this, Tools.class).putExtra("remote", i == 5));
                return;
              }
              EditText e = new EditText(this);
              e.setText(address);
              e.setSingleLine();
              e.setInputType(8194);
              menuBuilder()
                  .setTitle("同一台电脑的新地址")
                  .setView(e)
                  .setPositiveButton(
                      "连接",
                      (a, z) -> {
                        String ip = e.getText().toString().trim();
                        if (!Client.local(ip)) {
                          toast("需要局域网 IPv4 地址");
                          return;
                        }
                        address = ip;
                        prefs.edit().putString("ip", ip).apply();
                        connect();
                      })
                  .setNegativeButton("取消", null)
                  .show();
            })
        .show();
  }

  void toast(String m) {
    Toast.makeText(this, m, Toast.LENGTH_LONG).show();
  }

  void stopCam() {
    if (camera != null) {
      try {
        camera.setPreviewCallback(null);
        camera.stopPreview();
      } catch (Exception ignore) {
      }
      camera.release();
      camera = null;
    }
  }

  public void onBackPressed() {
    if (scanning) {
      stopCam();
      scanning = false;
      setContentView(home);
      connect();
    } else if (full) {
      setFull(false);
    } else super.onBackPressed();
  }

  public void onRequestPermissionsResult(int r, String[] p, int[] result) {
    super.onRequestPermissionsResult(r, p, result);
    if (result.length > 0 && result[0] == 0) scan();
    else toast("扫码需要相机权限");
  }

  void scan() {
    if (checkSelfPermission("android.permission.CAMERA") != PackageManager.PERMISSION_GRANTED) {
      requestPermissions(new String[] {"android.permission.CAMERA"}, 1);
      return;
    }
    epoch++;
    hidePanel();
    scanning = true;
    stopCam();
    FrameLayout root = new FrameLayout(this);
    SurfaceView view = new SurfaceView(this);
    root.addView(view);
    TextView banner = new TextView(this);
    banner.setText("   对准电脑上的「安卓客户端」二维码     ·     点此返回   ");
    banner.setTextSize(16);
    banner.setPadding(20, 20, 20, 20);
    banner.setBackgroundColor(0xbb000000);
    banner.setOnClickListener(v -> onBackPressed());
    root.addView(
        banner, new FrameLayout.LayoutParams(-2, -2, Gravity.CENTER_HORIZONTAL | Gravity.BOTTOM));
    view.getHolder()
        .addCallback(
            new SurfaceHolder.Callback() {
              public void surfaceCreated(SurfaceHolder h) {
                if (!scanning) return;
                try {
                  camera = Camera.open();
                  Camera.Parameters params = camera.getParameters();
                  Camera.Size best = null;
                  for (Camera.Size s : params.getSupportedPreviewSizes())
                    if (best == null || Math.abs(s.width - 1280) < Math.abs(best.width - 1280))
                      best = s;
                  if (best != null) params.setPreviewSize(best.width, best.height);
                  if (params.getSupportedFocusModes().contains("continuous-picture"))
                    params.setFocusMode("continuous-picture");
                  params.setPreviewFormat(ImageFormat.NV21);
                  camera.setParameters(params);
                  camera.setPreviewDisplay(h);
                  camera.startPreview();
                  next(camera);
                } catch (Exception e) {
                  toast("相机不可用，请检查权限");
                  ui.post(
                      () -> {
                        if (scanning) onBackPressed();
                      });
                }
              }

              public void surfaceChanged(SurfaceHolder h, int f, int w, int y) {}

              public void surfaceDestroyed(SurfaceHolder h) {
                stopCam();
              }
            });
    setContentView(root);
  }

  void next(Camera cam) {
    if (cam != camera || !scanning) return;
    cam.setOneShotPreviewCallback(
        (data, c) -> {
          if (c != camera) return;
          Camera.Size s = c.getParameters().getPreviewSize();
          pool.execute(
              () -> {
                try {
                  PlanarYUVLuminanceSource lum =
                      new PlanarYUVLuminanceSource(
                          data, s.width, s.height, 0, 0, s.width, s.height, false);
                  String txt =
                      new QRCodeReader()
                          .decode(new BinaryBitmap(new HybridBinarizer(lum)))
                          .getText();
                  String[] fields = txt.split("[|]");
                  if (fields.length != 4 || !fields[0].equals("LD3")) throw new Exception();
                  Client temp = new Client(fields[1], fields[2], fields[3]);
                  ui.post(
                      () -> {
                        if (camera == c && scanning) join(temp);
                      });
                } catch (Exception e) {
                  ui.postDelayed(() -> next(c), 160);
                }
              });
        });
  }

  void join(Client temp) {
    stopCam();
    scanning = false;
    setContentView(home);
    frame = null;
    show("请在电脑上确认配对 · " + temp.host);
    int i = ++epoch;
    pool.execute(
        () -> {
          try {
            String id =
                (String)
                    new JSONTokener(new String(temp.get("join"), StandardCharsets.UTF_8))
                        .nextValue();
            ui.post(
                () -> {
                  if (epoch != i) return;
                  address = temp.host;
                  pin = temp.pin;
                  key = id;
                  prefs
                      .edit()
                      .putString("ip", address)
                      .putString("pin", pin)
                      .putString("key", key)
                      .apply();
                  connect();
                });
          } catch (Exception e) {
            ui.post(
                () -> {
                  if (epoch == i) {
                    show(e instanceof Client.Denied ? "二维码已失效，请重新生成" : "无法连接，检查网卡、专用网络和防火墙");
                    toast(status);
                  }
                });
          }
        });
  }

  class Dashboard extends View {
    Paint p = new Paint(3);
    float w, h, pad;
    String gpu = "", watts = "";
    String[] labels = {"GPU 温度", "GPU 负载", "前台游戏", "显存占用", "CPU 负载", "系统内存"};
    String[] unit = {"°C", "%", "FPS", "GiB", "%", "%"}, values = new String[6];
    float[][] history = new float[6][48];
    int count;
    int mint = 0xfff2f4f7, muted = 0xff9ca6af;

    Dashboard(Context c) {
      super(c);
      setBackgroundColor(0xff000000);
      setClickable(true);
    }

    void clear() {
      gpu = watts = "";
      count = 0;
      Arrays.fill(values, null);
    }

    void update(JSONObject o) {
      gpu = o.optString("gpu", "NVIDIA 数据不可用");
      watts = o.optString("watts", "");
      Matcher m = Pattern.compile("[0-9]+(?=%)").matcher(o.optString("system", ""));
      String[] a = {
        o.optString("temp", null),
        o.optString("load", null),
        o.optString("fps", null),
        o.optString("used", null),
        m.find() ? m.group() : null,
        m.find() ? m.group() : null
      };
      unit[3] = o.has("total") ? "/ " + o.optString("total") + " GiB" : "GiB";
      values = a;
      for (int j = 0; j < 6; j++) {
        float[] line = history[j];
        System.arraycopy(line, 1, line, 0, 47);
        line[47] = -1;
        try {
          line[47] = Float.parseFloat(a[j]);
        } catch (Exception ignore) {
        }
      }
      count = Math.min(48, count + 1);
    }

    void text(Canvas c, String s, float x, float y, float scale, int color, float max) {
      p.setColor(color);
      p.setTextSize(scale * h);
      p.setStyle(Paint.Style.FILL);
      p.setTypeface(Typeface.DEFAULT);
      float width = p.measureText(s);
      if (width > max) p.setTextSize(p.getTextSize() * max / width);
      c.drawText(s, x, y, p);
    }

    void box(Canvas c, float x, float y, float width, float height, int color) {
      p.setStyle(Paint.Style.FILL);
      p.setColor(color);
      c.drawRoundRect(x, y, x + width, y + height, h * .032f, h * .032f, p);
    }

    public void onDraw(Canvas c) {
      super.onDraw(c);
      w = getWidth();
      h = getHeight();
      pad = Math.max(h * .045f, w * .037f);
      if (mirror && overlay) {
        c.drawColor(theme().equals("dark") ? Color.BLACK : 0xfffafaf9);
        if (frame != null) {
          float
              top = full ? 0 : Math.max(h * .13f, 52 * getResources().getDisplayMetrics().density),
              bottom = full ? h : h * .9f;
          float r = Math.min(w / frame.getWidth(), (bottom - top) / frame.getHeight());
          float dx = (w - r * frame.getWidth()) / 2,
              dy = (bottom - top - r * frame.getHeight()) / 2;
          p.setColor(Color.WHITE);
          c.drawBitmap(frame, null, new RectF(dx, top + dy, w - dx, bottom - dy), p);
        }
        return;
      }
      if (mirror && frame != null) {
        float r = Math.min(w / frame.getWidth(), h / frame.getHeight());
        float dx = (w - r * frame.getWidth()) / 2, dy = (h - r * frame.getHeight()) / 2;
        p.setColor(Color.WHITE);
        c.drawBitmap(frame, null, new RectF(dx, dy, w - dx, h - dy), p);
        if (full) return;
      }
      if (mirror && frame != null) box(c, 0, 0, w, h * .15f, 0xd0040709);
      text(c, "LinkDesk", pad, .095f * h, .064f, Color.WHITE, .2f * w);
      if (!mirror || frame != null) text(c, status, w * .24f, .092f * h, .039f, mint, .39f * w);
      text(c, "连接设置", .82f * w, .093f * h, .044f, Color.WHITE, .14f * w);
      if (key.isEmpty()) {
        text(c, "把手机变成电脑副屏", pad, .37f * h, .102f, Color.WHITE, w * .75f);
        text(
            c,
            "同一 Wi-Fi 或 USB 网络共享  /  在电脑打开 LinkDesk 0.8.1",
            pad,
            .5f * h,
            .047f,
            muted,
            .86f * w);
        box(c, pad, h * .62f, w * .29f, h * .17f, mint);
        text(c, "扫码配对   ↗", pad + h * .066f, .733f * h, .059f, 0xff081813, .22f * w);
        return;
      }
      text(c, mirror ? "性能面板" : "窗口镜像", .65f * w, .093f * h, .044f, mint, .14f * w);
      if (mirror) {
        if (frame == null) text(c, status, pad, h * .56f, .079f, Color.WHITE, w * .8f);
        else text(c, "轻触切换全屏", pad, h * .96f, .036f, Color.WHITE, w * .5f);
        return;
      }
      float gap = h * .026f, cw = (w - 2 * pad - 2 * gap) / 3, ch = h * .355f;
      for (int j = 0; j < 6; j++) {
        float x = pad + j % 3 * (cw + gap), y = h * .16f + j / 3 * (ch + gap);
        box(c, x, y, cw, ch, 0xff121619);
        text(c, labels[j], x + h * .04f, y + h * .079f, .042f, muted, cw * .8f);
        float[] line = history[j];
        int color = j == 0 ? (line[47] >= 85 ? 0xffffb57a : mint) : Color.WHITE;
        text(
            c,
            values[j] == null ? "—" : values[j],
            x + .04f * h,
            y + .234f * h,
            .137f,
            color,
            cw * .53f);
        text(c, unit[j], x + cw * .62f, y + .23f * h, .043f, muted, cw * .34f);
        float top = j == 2 ? 120 : j == 3 ? 8 : 100;
        for (int k = 48 - count; k < 48; k++) top = Math.max(top, line[k]);
        p.setColor(0x9991dec8);
        p.setStrokeWidth(Math.max(1, h * .004f));
        for (int k = 49 - count; k < 48; k++) {
          if (line[k] < 0 || line[k - 1] < 0) continue;
          float step = (cw - .08f * h) / 47;
          float bottom = y + .332f * h;
          c.drawLine(
              x + .04f * h + (k - 1) * step,
              bottom - .07f * h * line[k - 1] / top,
              x + .04f * h + k * step,
              bottom - .07f * h * line[k] / top,
              p);
        }
      }
      text(
          c,
          gpu + (watts.isEmpty() ? "" : "   ·   " + watts + " W"),
          pad,
          h * .966f,
          .036f,
          muted,
          w * .54f);
      text(c, values[2] == null ? "等待前台帧率" : address, .62f * w, h * .966f, .036f, muted, .34f * w);
    }

    public boolean onTouchEvent(MotionEvent e) {
      if (e.getAction() != MotionEvent.ACTION_UP) return true;
      float x = e.getX() / w, y = e.getY() / h;
      if (full) {
        setFull(false);
        return true;
      }
      if (y < .16f && x > .8f) settings();
      else if (key.isEmpty()) {
        if (y > .55f && x < .45f) scan();
      } else if (y < .16f && x > .59f) {
        mirror = !mirror;
        prefs.edit().putBoolean("mirror", mirror).apply();
        connect();
      } else if (mirror && frame != null) {
        full = true;
        invalidate();
      }
      return true;
    }
  }
}
