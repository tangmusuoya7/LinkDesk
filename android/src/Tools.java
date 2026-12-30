package app.linkdesk.panel;

import android.app.*;
import android.content.*;
import android.database.Cursor;
import android.net.Uri;
import android.os.*;
import android.view.*;
import android.webkit.*;
import android.widget.*;
import java.io.*;
import java.nio.charset.StandardCharsets;
import java.security.*;
import java.util.concurrent.*;
import javax.net.ssl.HttpsURLConnection;
import org.json.*;

public class Tools extends Activity {
  Client c;
  WebView web;
  JSONArray entries = new JSONArray();
  boolean ready = false;
  String prev = "";
  Handler h = new Handler(Looper.getMainLooper());
  ExecutorService io = Executors.newSingleThreadExecutor(),
      events = Executors.newSingleThreadExecutor();
  volatile boolean busy, paused, cancelled, closed;
  boolean remote, loading;
  String id = "", latest = "";
  long expected;

  void emit(String k, Object obj) {
    h.post(
        () -> {
          if (!closed && ready)
            web.evaluateJavascript(
                "window.onTools("
                    + JSONObject.quote(k)
                    + ","
                    + (obj instanceof String ? JSONObject.quote((String) obj) : obj.toString())
                    + ")",
                null);
        });
  }

  void say(String s) {
    emit("status", s);
  }

  public void onCreate(Bundle b) {
    SharedPreferences p = getSharedPreferences("panel", 0);
    setTheme(
        p.getString(
                    "theme",
                    (getResources().getConfiguration().uiMode & 48) == 32 ? "dark" : "light")
                .equals("light")
            ? android.R.style.Theme_Material_Light_NoActionBar
            : android.R.style.Theme_Material_NoActionBar);
    super.onCreate(b);
    try {
      c = new Client(p.getString("ip", ""), p.getString("pin", ""), p.getString("key", ""));
    } catch (Exception ex) {
      finish();
      return;
    }
    remote = getIntent().getBooleanExtra("remote", false);
    String theme =
        p.getString(
            "theme", (getResources().getConfiguration().uiMode & 48) == 32 ? "dark" : "light");
    web = new WebView(this);
    web.setBackgroundColor(theme.equals("dark") ? 0xff000000 : 0xfffafaf9);
    WebSettings opts = web.getSettings();
    opts.setAllowFileAccess(false);
    opts.setAllowContentAccess(false);
    opts.setBlockNetworkLoads(true);
    opts.setJavaScriptEnabled(true);
    web.setWebViewClient(
        new WebViewClient() {
          @Override
          public boolean shouldOverrideUrlLoading(WebView v, WebResourceRequest r) {
            String uri = r.getUrl().toString();
            if (uri.equals("linkdesk://light") || uri.equals("linkdesk://dark"))
              p.edit().putString("theme", r.getUrl().getHost()).apply();
            return true;
          }
        });
    web.addJavascriptInterface(new Bridge(), "LinkTools");
    setContentView(web);
    getWindow().getDecorView().setSystemUiVisibility(5894);
    try (InputStream in = getAssets().open("display.html");
        ByteArrayOutputStream out = new ByteArrayOutputStream()) {
      byte[] buf = new byte[16384];
      int n;
      while ((n = in.read(buf)) != -1) out.write(buf, 0, n);
      String html =
          out.toString("UTF-8")
              .replace("appearance(initial)", "appearance('" + theme + "')")
              .replace("window.LDnative=true", "window.LDnative=true;window.remoteTab=" + remote);
      web.loadDataWithBaseURL("https://panel.invalid/", html, "text/html", "UTF-8", null);
    } catch (Exception e) {
      finish();
    }
  }

  public class Bridge {
    @JavascriptInterface
    public void ready() {
      h.post(
          () -> {
            if (!ready) {
              ready = true;
              refresh();
            }
          });
    }

    @JavascriptInterface
    public void mode(boolean on) {
      h.post(() -> remote = on);
    }

    @JavascriptInterface
    public void back() {
      h.post(() -> onBackPressed());
    }

    @JavascriptInterface
    public void pause(boolean value) {
      paused = value;
    }

    @JavascriptInterface
    public void cancel() {
      cancelled = true;
      paused = false;
    }

    @JavascriptInterface
    public void pasteText() {
      h.post(() -> {
        ClipboardManager cb = (ClipboardManager)getSystemService(CLIPBOARD_SERVICE);
        ClipData clip = cb.getPrimaryClip();
        CharSequence text = clip == null || clip.getItemCount()==0 ? null : clip.getItemAt(0).getText();
        if (text==null || text.length()>16000) say("剪贴板为空或文字过长");
        else emit("paste",text.toString());
      });
    }

    @JavascriptInterface
    public void sendText(String s) {
      if (s == null || s.trim().isEmpty()) return;
      h.post(
          () ->
              send(
                  () -> {
                    post("text", s.getBytes(StandardCharsets.UTF_8), null);
                    emit("sent", true);
                  }));
    }

    @JavascriptInterface
    public void pick() {
      h.post(
          () -> {
            if (!busy && !closed)
              startActivityForResult(
                  new Intent(Intent.ACTION_OPEN_DOCUMENT)
                      .setType("*/*")
                      .addCategory(Intent.CATEGORY_OPENABLE),
                  1);
          });
    }

    @JavascriptInterface
    public void item(String key) {
      h.post(
          () -> {
            if (busy || closed) return;
            for (int i = 0; i < entries.length(); i++) {
              JSONObject e = entries.optJSONObject(i);
              if (!e.optString("ID").equals(key)) continue;
              String name = e.optString("Name");
              if (name.isEmpty()) {
                ((ClipboardManager) getSystemService(CLIPBOARD_SERVICE))
                    .setPrimaryClip(ClipData.newPlainText("LinkDesk", e.optString("Text")));
                say("已复制");
              } else {
                id = key;
                expected = e.optLong("Size");
                startActivityForResult(
                    new Intent(Intent.ACTION_CREATE_DOCUMENT)
                        .setType("application/octet-stream")
                        .putExtra(Intent.EXTRA_TITLE, name)
                        .addCategory(Intent.CATEGORY_OPENABLE),
                    2);
              }
              break;
            }
          });
    }

    @JavascriptInterface
    public void control(String a, int x, int y) {
      if (a == null || !a.matches("move|scroll|left|right|plus|minus|prev|next|play|mute|lock"))
        return;
      h.post(
          () -> {
            if (!remote || closed) return;
            if (a.equals("lock"))
              new AlertDialog.Builder(Tools.this)
                  .setMessage("锁定电脑并关闭遥控？")
                  .setPositiveButton("锁屏", (d, j) -> command(a, 0, 0))
                  .setNegativeButton("取消", null)
                  .show();
            else command(a, x, y);
          });
    }
  }

  void refresh() {
    if (closed || loading) return;
    loading = true;
    ioState.execute(
        () -> {
          try {
            JSONArray data = new JSONArray(new String(c.get("state"), "UTF-8"));
            JSONArray list = data.getJSONArray(0);
            boolean allowed = data.optBoolean(1);
            String key =
                (list.length() == 0 ? "empty" : list.optJSONObject(0).optString("ID")) + allowed;
            h.post(
                () -> {
                  if (closed || key.equals(prev)) return;
                  prev = key;
                  entries = list;
                  emit("state", new JSONArray().put(list).put(allowed));
                });
          } catch (Exception e) {
            if (!busy) say("连接中断，正在重试");
          }
          h.post(
              () -> {
                loading = false;
                if (!closed) h.postDelayed(() -> refresh(), 1800);
              });
        });
  }

  ExecutorService ioState = Executors.newSingleThreadExecutor();

  interface Job {
    void run() throws Exception;
  }

  void send(Job j) {
    if (busy) return;
    busy = true;
    paused = cancelled = false;
    emit("busy", true);
    say("正在传输…");
    io.execute(
        () -> {
          try {
            j.run();
            say("传输完成");
          } catch (Exception e) {
            say(cancelled ? "已取消" : "传输失败，请检查连接和剩余空间");
          }
          h.post(
              () -> {
                busy = false;
                emit("busy", false);
              });
        });
  }

  long post(String path, byte[] b, String sha) throws Exception {
    HttpsURLConnection x = c.open(path);
    try {
      x.setDoOutput(true);
      x.setFixedLengthStreamingMode(b.length);
      x.setReadTimeout(30000);
      if (sha != null) x.setRequestProperty("X-SHA256", sha);
      try (OutputStream o = x.getOutputStream()) {
        o.write(b);
      }
      if (x.getResponseCode() != 200) throw new IOException();
      if (sha == null) return 0;
      try (BufferedReader r = new BufferedReader(new InputStreamReader(x.getInputStream()))) {
        return Long.parseLong(r.readLine());
      }
    } finally {
      x.disconnect();
    }
  }

  void check() throws Exception {
    while (paused && !cancelled) Thread.sleep(120);
    if (cancelled || closed) throw new IOException();
  }

  void progress(long n, long total, long start) {
    double rate = n / Math.max(1., SystemClock.elapsedRealtime() - start) * 1000;
    say(
        String.format(
            java.util.Locale.US,
            "%.1f%%   ·   %.2f MiB/s   ·   约 %.0f 秒",
            n * 100. / Math.max(1, total),
            rate / 1048576,
            (total - n) / Math.max(1, rate)));
  }

  public void onActivityResult(int code, int result, Intent data) {
    if (result != RESULT_OK || data == null || data.getData() == null) return;
    Uri uri = data.getData();
    if (code == 1) send(() -> upload(uri));
    else if (code == 2) send(() -> download(uri));
  }

  void upload(Uri uri) throws Exception {
    ContentResolver cr = getContentResolver();
    String name;
    long size;
    try (Cursor cur = cr.query(uri, new String[] {"_display_name", "_size"}, null, null, null)) {
      if (cur == null || !cur.moveToFirst() || cur.isNull(1)) throw new IOException();
      name = cur.getString(0);
      size = cur.getLong(1);
    }
    String key =
        new JSONArray(
                "["
                    + new String(c.get("start?size=" + size + "&a=" + Uri.encode(name)), "UTF-8")
                    + "]")
            .getString(0);
    long n = 0, start = SystemClock.elapsedRealtime();
    try (DataInputStream in = new DataInputStream(cr.openInputStream(uri))) {
      do {
        check();
        byte[] b = new byte[(int) Math.min(2097152, size - n)];
        in.readFully(b);
        String hash =
            String.format(
                java.util.Locale.US,
                "%064x",
                new java.math.BigInteger(1, MessageDigest.getInstance("SHA-256").digest(b)));
        long next = n + b.length;
        for (int retry = 0; ; retry++) {
          check();
          try {
            if (post("chunk?a=" + key + "&pos=" + n, b, hash) != next) throw new IOException();
            break;
          } catch (Exception e) {
            if (retry >= 4) throw e;
            Thread.sleep(800L << retry);
            try {
              if (Long.parseLong(new String(c.get("offset?a=" + key), "UTF-8").trim()) == next
                  && next != 0) break;
            } catch (Exception ignored) {
            }
          }
        }
        n = next;
        progress(n, size, start);
      } while (n < size);
    } catch (Exception e) {
      try {
        c.get("abort?a=" + key);
      } catch (Exception ignored) {
      }
      throw e;
    }
  }

  void download(Uri uri) throws Exception {
    HttpsURLConnection x = c.open("download?a=" + id);
    x.setReadTimeout(30000);
    long n = 0, start = SystemClock.elapsedRealtime();
    try {
      if (x.getResponseCode() != 200) throw new IOException();
      try (InputStream in = x.getInputStream();
          OutputStream out = getContentResolver().openOutputStream(uri, "wt")) {
        byte[] buf = new byte[131072];
        int len;
        while ((len = in.read(buf)) != -1) {
          check();
          out.write(buf, 0, len);
          n += len;
          if (n % 1048576 < len) progress(n, expected, start);
        }
        if (n != expected) throw new IOException();
      }
    } finally {
      x.disconnect();
    }
  }

  int pendingX, pendingY;
  boolean scheduled;

  void flushMove() {
    int x = pendingX, y = pendingY;
    pendingX = pendingY = 0;
    if (closed || !remote || (x == 0 && y == 0)) {
      scheduled = false;
      return;
    }
    events.execute(
        () -> {
          try {
            c.get("control?a=move&x=" + x + "&y=" + y);
          } catch (Exception e) {
            say("请在电脑设置中允许安卓遥控");
          }
          if (!closed) h.post(this::flushMove);
        });
  }

  void command(String a, int x, int y) {
    if (a.equals("move")) {
      pendingX += x;
      pendingY += y;
      if (!scheduled) {
        scheduled = true;
        h.postDelayed(this::flushMove, 16);
      }
      return;
    }
    events.execute(
        () -> {
          try {
            c.get("control?a=" + a + "&x=" + x + "&y=" + y);
          } catch (Exception e) {
            say("请在电脑设置中允许安卓遥控");
          }
        });
  }

  public void onBackPressed() {
    if (!busy) finish();
    else say("请先取消传输或等待完成");
  }

  public void onDestroy() {
    closed = cancelled = true;
    h.removeCallbacksAndMessages(null);
    io.shutdownNow();
    events.shutdownNow();
    ioState.shutdownNow();
    web.destroy();
    super.onDestroy();
  }
}
