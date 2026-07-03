package hcore

// PreferTunService reports whether outbound TUN should run in the tunnel helper
// (HiddifyCli / HiddifyTunnelService) instead of in-process sing-tun.
func PreferTunService() bool {
	if static.HiddifyOptions == nil {
		return false
	}
	return static.HiddifyOptions.EnableTunService
}
