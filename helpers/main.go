package helpers

func BoolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func StdMac(mac string) string {
	m := ""
	for i := range len(mac) {
		if i > 0 && i%2 == 0 {
			m += ":"
		}
		m += string(mac[i])
	}
	return m
}

func StdMacs(macs []string) []string {
	for i, mac := range macs {
		macs[i] = StdMac(mac)
	}
	return macs
}
