package chains

import (
	"aura-proxy/internal/pkg/chains/trezoa"
)

var PossibleChainsMethods = map[string]map[string]uint{
	trezoa.ChainName: trezoa.MethodList,
}
