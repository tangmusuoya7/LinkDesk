package app.linkdesk.panel;

import java.io.*;
import java.net.*;
import java.security.*;
import java.security.cert.*;
import java.util.Locale;
import javax.net.ssl.*;

final class Client {
  final String host, pin, token;
  final SSLSocketFactory sockets;

  static boolean local(String ip) {
    if (!ip.matches("[0-9]{1,3}(\\.[0-9]{1,3}){3}")) return false;
    String[] parts = ip.split("\\.");
    for (String x : parts) if (Integer.parseInt(x) > 255) return false;
    int b = Integer.parseInt(parts[1]);
    return ip.startsWith("10.")
        || ip.startsWith("192.168.")
        || ip.startsWith("172.") && b >= 16 && b <= 31;
  }

  static String hash(X509Certificate c) throws Exception {
    StringBuilder b = new StringBuilder();
    for (byte v : MessageDigest.getInstance("SHA-256").digest(c.getPublicKey().getEncoded()))
      b.append(String.format(Locale.US, "%02x", v & 255));
    return b.toString();
  }

  Client(String ip, String fingerprint, String key) throws Exception {
    if (!local(ip) || !fingerprint.matches("[a-f0-9]{64}") || !key.matches("[a-zA-Z0-9_-]{32}"))
      throw new IOException();
    host = ip;
    pin = fingerprint;
    token = key;
    SSLContext sc = SSLContext.getInstance("TLS");
    sc.init(
        null,
        new TrustManager[] {
          new X509TrustManager() {
            public X509Certificate[] getAcceptedIssuers() {
              return new X509Certificate[0];
            }

            public void checkClientTrusted(X509Certificate[] chain, String auth)
                throws CertificateException {
              throw new CertificateException();
            }

            public void checkServerTrusted(X509Certificate[] chain, String auth)
                throws CertificateException {
              try {
                if (chain != null && chain.length > 0 && pin.equals(hash(chain[0]))) return;
              } catch (Exception ex) {
                throw new CertificateException(ex);
              }
              throw new CertificateException("Device identity changed");
            }
          }
        },
        null);
    sockets = sc.getSocketFactory();
  }

  static class Denied extends IOException {}

  int percent = -1;

  HttpsURLConnection open(String endpoint) throws Exception {
    HttpsURLConnection c =
        (HttpsURLConnection)
            new URL("https://" + host + ":39241/" + endpoint).openConnection(Proxy.NO_PROXY);
    c.setSSLSocketFactory(sockets);
    c.setHostnameVerifier(
        (h, s) -> {
          try {
            return h.equals(host) && pin.equals(hash((X509Certificate) s.getPeerCertificates()[0]));
          } catch (Exception e) {
            return false;
          }
        });
    c.setInstanceFollowRedirects(false);
    c.setConnectTimeout(3200);
    c.setReadTimeout(endpoint.equals("join") ? 62000 : 4500);
    c.setRequestMethod("POST");
    c.setRequestProperty("X-Key", token);
    c.setUseCaches(false);
    if (!endpoint.equals("join")) {
      c.setRequestProperty(
          "X-Model",
          android.util.Base64.encodeToString(
              android.os.Build.MODEL.getBytes(java.nio.charset.StandardCharsets.UTF_8),
              android.util.Base64.NO_WRAP));
      if (percent >= 0 && percent <= 100)
        c.setRequestProperty("X-Battery", Integer.toString(percent));
    }
    return c;
  }

  interface FrameSink {
    boolean accept(byte[] data, int size);
  }

  void frames(FrameSink sink) throws Exception {
    HttpsURLConnection c = open("frames");
    c.setRequestProperty("Accept-Encoding", "identity");
    try {
      int code = c.getResponseCode();
      if (code == 403) throw new Denied();
      if (code == 204) return;
      if (code != 200) throw new IOException();
      try (DataInputStream in =
          new DataInputStream(new BufferedInputStream(c.getInputStream(), 65536))) {
        byte[] buf = new byte[131072];
        while (true) {
          int n;
          try {
            n = in.readInt();
          } catch (EOFException end) {
            return;
          }
          if (n <= 0 || n > 6291456) throw new IOException();
          if (n > buf.length) buf = new byte[n];
          in.readFully(buf, 0, n);
          if (!sink.accept(buf, n)) return;
        }
      }
    } finally {
      c.disconnect();
    }
  }

  byte[] get(String endpoint) throws Exception {
    HttpsURLConnection c = open(endpoint);
    try {
      int code = c.getResponseCode();
      if (code == 403) throw new Denied();
      if (code == 204) return null;
      if (code != 200) throw new IOException();
      try (InputStream in = c.getInputStream();
          ByteArrayOutputStream out = new ByteArrayOutputStream()) {
        byte[] b = new byte[16384];
        int n;
        while ((n = in.read(b)) != -1) {
          if (out.size() + n > 8388608) throw new IOException();
          out.write(b, 0, n);
        }
        return out.toByteArray();
      }
    } finally {
      c.disconnect();
    }
  }
}
