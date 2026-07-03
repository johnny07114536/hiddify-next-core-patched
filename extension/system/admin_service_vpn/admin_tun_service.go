package admin_service_vpn

import (
	"github.com/sagernet/sing-box/option"

	ex "github.com/hiddify/hiddify-core/extension"
	hcore "github.com/hiddify/hiddify-core/v2/hcore"
	tunnelservice "github.com/hiddify/hiddify-core/v2/hcore/tunnelservice"
	hutils "github.com/hiddify/hiddify-core/v2/hutils"
	C "github.com/sagernet/sing-box/constant"
)

type AdminServiceExtensionData struct {
	Count int `json:"count"` // Number of counts for the extension
}

var _ ex.Extension = (*AdminServiceExtension)(nil)

// AdminServiceExtension represents the core functionality of the extension
type AdminServiceExtension struct {
	ex.Base[AdminServiceExtensionData]
	tunInboundOptions *option.TunInboundOptions
	localProxyPort    int32
	serverUsername    string
	serverPassword    string
}

func (b *AdminServiceExtension) captureLocalProxy(inb option.Inbound) {
	switch inb.Type {
	case C.TypeSOCKS:
		if d, ok := inb.Options.(*option.SocksInboundOptions); ok {
			b.localProxyPort = int32(d.ListenPort)
			if d.Users != nil && len(d.Users) > 0 {
				b.serverUsername = d.Users[0].Username
				b.serverPassword = d.Users[0].Password
			}
		}
	case C.TypeMixed:
		if d, ok := inb.Options.(*option.HTTPMixedInboundOptions); ok {
			b.localProxyPort = int32(d.ListenPort)
		}
	}
}

func (b *AdminServiceExtension) OnMainServicePreStart(singconfig *option.Options) error {
	if hutils.TunAllowed() && !hcore.PreferTunService() {
		return nil
	}
	newInbounds := make([]option.Inbound, 0, len(singconfig.Inbounds))

	for _, inb := range singconfig.Inbounds {
		if inb.Type == C.TypeTun {
			if d, ok := inb.Options.(*option.TunInboundOptions); ok {
				b.tunInboundOptions = d
			}
		} else {
			b.captureLocalProxy(inb)
			newInbounds = append(newInbounds, inb)
		}
	}

	singconfig.Inbounds = newInbounds
	return nil
}

func (b *AdminServiceExtension) OnMainServiceStart() error {
	if b.tunInboundOptions == nil || b.localProxyPort == 0 {
		return nil
	}
	return tunnelservice.ActivateTunnelService(&tunnelservice.TunnelStartRequest{
		// Ipv6:                   len(b.tunInboundOptions.Inet6Address) > 0,
		Ipv6:                   true,
		ServerPort:             b.localProxyPort,
		ServerUsername:         b.serverUsername,
		ServerPassword:         b.serverPassword,
		StrictRoute:            b.tunInboundOptions.StrictRoute,
		Stack:                  b.tunInboundOptions.Stack,
		EndpointIndependentNat: b.tunInboundOptions.EndpointIndependentNat,
	})}

func (b *AdminServiceExtension) OnMainServiceClose() error {
	if b.tunInboundOptions == nil || b.localProxyPort == 0 {
		return nil
	}
	return tunnelservice.DeactivateTunnelService()
}

func NewAdminServiceExtension() ex.Extension {
	return &AdminServiceExtension{}
}

func init() {
	ex.RegisterExtension(
		ex.ExtensionFactory{
			Id:          "github.com/hiddify/hiddify-core/extension/system/admin_service_vpn", // Package identifier
			Title:       "Admin Service",                                                      // Display title of the extension
			Description: "System Extension",                                                   // Brief description of the extension
			Builder:     NewAdminServiceExtension,                                             // Function to create a new instance
		},
	)
}
