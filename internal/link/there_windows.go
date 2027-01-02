package link

import "net"

// Works is false until somebody has tried this on Windows.
const Works = false

func there(net.Conn) bool { return false }
