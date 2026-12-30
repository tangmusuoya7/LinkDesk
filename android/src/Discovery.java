package app.linkdesk.panel;

import java.net.*;
import java.security.SecureRandom;
import java.util.Arrays;
import android.os.SystemClock;

final class Discovery {
  // Replies are hints only. Never save an address until TLS pinning and
  // the existing pairing both succeed.
  static String find(Client previous) {
    try (DatagramSocket socket = new DatagramSocket()) {
      socket.setBroadcast(true);
      byte[] challenge = new byte[20];
      new SecureRandom().nextBytes(challenge);
      System.arraycopy(new byte[]{'L','D','9','?'},0,challenge,0,4);
      socket.send(new DatagramPacket(challenge,20,InetAddress.getByName("255.255.255.255"),39242));
      challenge[3]='!';
      long until=SystemClock.elapsedRealtime()+1300;
      while (SystemClock.elapsedRealtime()<until) {
        socket.setSoTimeout((int)Math.max(1,until-SystemClock.elapsedRealtime()));
        DatagramPacket packet = new DatagramPacket(new byte[21],21);
        socket.receive(packet);
        String host=packet.getAddress().getHostAddress();
        if(packet.getPort()!=39242 || packet.getLength()!=20 || !Client.local(host)
            || host.equals(previous.host) || !Arrays.equals(challenge,Arrays.copyOf(packet.getData(),20)))continue;
        try {
          new Client(host,previous.pin,previous.token).get("live");
          return host;
        } catch(Exception ignored) {}
      }
    } catch(Exception ignored) {}
    return null;
  }
}
