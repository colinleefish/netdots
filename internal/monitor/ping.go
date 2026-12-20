package monitor

import (
	"context"
	"errors"
	"net"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"
	"golang.org/x/net/ipv6"
)

func pingHost(ctx context.Context, target string) error {
	host := strings.Trim(target, "[]")
	ip, err := resolvePingIP(ctx, host)
	if err != nil {
		return err
	}
	err = pingICMP(ctx, ip)
	if runtime.GOOS == "darwin" || err == nil || !listenFailed(err) {
		return err
	}
	return pingExec(ctx, host)
}

func resolvePingIP(ctx context.Context, host string) (net.IP, error) {
	if ip := net.ParseIP(host); ip != nil {
		return ip, nil
	}
	addrs, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	var fallback net.IP
	for _, addr := range addrs {
		if addr.IP == nil {
			continue
		}
		if addr.IP.To4() != nil {
			return addr.IP, nil
		}
		if fallback == nil {
			fallback = addr.IP
		}
	}
	if fallback == nil {
		return nil, errors.New("no IP address")
	}
	return fallback, nil
}

func pingICMP(ctx context.Context, ip net.IP) error {
	network, listen, proto := "udp4", "0.0.0.0", 1
	var echoType icmp.Type = ipv4.ICMPTypeEcho
	dstIP := ip.To4()
	if dstIP == nil {
		network, listen, proto = "udp6", "::", 58
		echoType = ipv6.ICMPTypeEchoRequest
		dstIP = ip
	}
	conn, err := icmp.ListenPacket(network, listen)
	if err != nil {
		return err
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}
	seq := 1
	id := os.Getpid() & 0xffff
	msg := icmp.Message{Type: echoType, Body: &icmp.Echo{ID: id, Seq: seq, Data: []byte("NetDots")}}
	payload, err := msg.Marshal(nil)
	if err != nil {
		return err
	}
	if _, err = conn.WriteTo(payload, &net.UDPAddr{IP: dstIP}); err != nil {
		return err
	}
	buf := make([]byte, 1500)
	for {
		n, peer, err := conn.ReadFrom(buf)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return err
		}
		reply, err := icmp.ParseMessage(proto, buf[:n])
		if err != nil {
			continue
		}
		echo, ok := reply.Body.(*icmp.Echo)
		if !ok || echo.ID != id || echo.Seq != seq {
			continue
		}
		if reply.Type != ipv4.ICMPTypeEchoReply && reply.Type != ipv6.ICMPTypeEchoReply {
			continue
		}
		if peerIP := addrIP(peer); peerIP != nil && !peerIP.Equal(dstIP) && !peerIP.Equal(ip) {
			continue
		}
		return nil
	}
}

func addrIP(addr net.Addr) net.IP {
	switch a := addr.(type) {
	case *net.UDPAddr:
		return a.IP
	case *net.IPAddr:
		return a.IP
	default:
		return nil
	}
}

func listenFailed(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "permission") || strings.Contains(msg, "not permitted") || strings.Contains(msg, "protocol not supported") || strings.Contains(msg, "invalid argument")
}

func pingExec(ctx context.Context, host string) error {
	timeout := 4 * time.Second
	if deadline, ok := ctx.Deadline(); ok {
		timeout = time.Until(deadline)
	}
	if timeout < time.Millisecond {
		return context.DeadlineExceeded
	}
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "ping", "-n", "1", "-w", strconv.Itoa(int(timeout.Milliseconds())), host)
	} else {
		seconds := int(timeout.Round(time.Second) / time.Second)
		if seconds < 1 {
			seconds = 1
		}
		cmd = exec.CommandContext(ctx, "ping", "-c", "1", "-W", strconv.Itoa(seconds), host)
	}
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("ping failed")
	}
	return nil
}
