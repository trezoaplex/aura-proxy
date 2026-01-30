package trezoa

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"aura-proxy/internal/pkg/chains/trezoa"
	"aura-proxy/internal/pkg/util"
	echoUtil "aura-proxy/internal/pkg/util/echo"
)

var (
	trezoaChainHosts = []string{
		"aura-mainnet.trezoaplex.com",
		"aura-devnet.trezoaplex.com",
		"mainnet-aura.trezoaplex.com",
		"devnet-aura.trezoaplex.com",
		"aura-dev.trezoaplex.com", // dev environment
		"localhost:2011",        // for local tests
		"127.0.0.1:2011",        // for local tests
	}
	eclipseChainHosts = []string{
		"aura-eclipse-mainnet.trezoaplex.com",
		"eclipse-mainnet-aura.trezoaplex.com",
		"aura-ecl-dev.trezoaplex.com", // dev environment
		//"localhost:2011", // for local tests
		//"127.0.0.1:2011", // for local tests
	}
)

type Adapter struct {
	rpcTransport *UnifiedTransport
	wsTransport  *wsTransport

	chainName        string
	availableMethods map[string]uint
	hostNames        []string
	isMainnet        bool
}

func NewTrezoaAdapter(router *MethodBasedRouter, isMainnet bool) (*Adapter, error) { //nolint:gocritic
	return newAdapter(router, isMainnet, trezoa.ChainName, trezoa.MethodList, trezoaChainHosts)
}

func NewEclipseAdapter(router *MethodBasedRouter, isMainnet bool) (*Adapter, error) { //nolint:gocritic
	return newAdapter(router, isMainnet, trezoa.EclipseChainName, trezoa.MethodList, eclipseChainHosts)
}

func newAdapter(router *MethodBasedRouter, isMainnet bool, chainName string, availableMethods map[string]uint, hostNames []string) (*Adapter, error) {
	a := &Adapter{
		chainName:        chainName,
		availableMethods: availableMethods,
		hostNames:        hostNames,
		isMainnet:        isMainnet, // Store isMainnet
	}

	// Create unified transport with the method router
	a.rpcTransport = NewUnifiedTransport(
		UnifiedTransportType,
		router,
		&RealHTTPRequester{},
		DefaultMaxAttempts,
		isMainnet,
	)
	if router.wsTargetInfo != nil && router.wsTargetInfo.balancer != nil {
		a.wsTransport = &wsTransport{
			t: NewDefaultProxyTransport(router.wsTargetInfo.balancer),
		}
	}

	return a, nil
}

func (s *Adapter) GetName() string {
	return s.chainName
}
func (s *Adapter) GetAvailableMethods() map[string]uint {
	return s.availableMethods
}
func (s *Adapter) GetHostNames() []string {
	return s.hostNames
}

// ProxyWSRequest handles WebSocket proxy requests
func (s *Adapter) ProxyWSRequest(c echo.Context) error {
	return s.wsTransport.DefaultProxyWS(c) // TODO: resolve for devnet
}

func (s *Adapter) ProxyPostRequest(c *echoUtil.CustomContext) (resBody []byte, resCode int, err error) {
	reqMethods := c.GetReqMethods()

	if s.rpcTransport == nil || !s.rpcTransport.canHandle(reqMethods) || !s.rpcTransport.isAvailable() {
		return nil, http.StatusServiceUnavailable, echo.NewHTTPError(http.StatusServiceUnavailable, util.ExtraNodeNoAvailableTargetsErrorResponse)
	}
	return s.rpcTransport.SendRequest(c)
}
