package main

import (
	"bytes"
	"net"
	"time"
)

// Only echo an opaque challenge while Android is paired. No device ID,
// hostname, credentials or hardware details are advertised over UDP.
func discovery() {
	c, err := net.ListenUDP("udp4", &net.UDPAddr{Port: 39242})
	if err != nil {
		return
	}
	defer c.Close()
	var buf [64]byte
	var next time.Time
	for {
		n, from, e := c.ReadFromUDP(buf[:])
		if e != nil {
			return
		}
		if n != 20 || !from.IP.IsPrivate() || !bytes.Equal(buf[:4], []byte("LD9?")) || time.Now().Before(next) {
			continue
		}
		mu.Lock()
		active := paired != ""
		mu.Unlock()
		if !active {
			continue
		}
		next = time.Now().Add(200 * time.Millisecond)
		buf[3] = '!'
		c.WriteToUDP(buf[:n], from)
	}
}
