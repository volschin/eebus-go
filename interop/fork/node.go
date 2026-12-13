// Package fork wraps one evcc-io EEBUS service behind an API of plain Go values.
// go generate derives package upstream (enbility stack) from this file.
package fork

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/service"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	cslpc "github.com/evcc-io/eebus-go/usecases/cs/lpc"
	cslpp "github.com/evcc-io/eebus-go/usecases/cs/lpp"
	eglpc "github.com/evcc-io/eebus-go/usecases/eg/lpc"
	eglpp "github.com/evcc-io/eebus-go/usecases/eg/lpp"
	gcpmgcp "github.com/evcc-io/eebus-go/usecases/gcp/mgcp"
	mamgcp "github.com/evcc-io/eebus-go/usecases/ma/mgcp"
	mampc "github.com/evcc-io/eebus-go/usecases/ma/mpc"
	mumpc "github.com/evcc-io/eebus-go/usecases/mu/mpc"
	shipapi "github.com/evcc-io/ship-go/api"
	"github.com/evcc-io/ship-go/cert"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

// Name identifies the stack in test output.
const Name = "fork"

const (
	phaseA = model.ElectricalConnectionPhaseNameTypeA
	phaseB = model.ElectricalConnectionPhaseNameTypeB
	phaseC = model.ElectricalConnectionPhaseNameTypeC
)

// Node is one EEBUS service playing a single role: cs, eg, mu, gcp or ma.
type Node struct {
	svc *service.Service

	mu        sync.Mutex
	connected map[string]bool

	deny atomic.Bool // cs: deny incoming writes instead of approving them

	csLPC   ucapi.CsLPCInterface
	csLPP   ucapi.CsLPPInterface
	egLPC   ucapi.EgLPCInterface
	egLPP   ucapi.EgLPPInterface
	muMPC   ucapi.MuMPCInterface
	maMPC   ucapi.MaMPCInterface
	gcpMGCP ucapi.GcpMGCPInterface
	maMGCP  ucapi.MaMGCPInterface
}

// New creates the service for role, listening on port, and adds the role's use cases.
func New(role string, port int) (*Node, error) {
	var (
		category   shipapi.DeviceCategoryType
		deviceType model.DeviceTypeType
		entityType model.EntityTypeType
	)

	switch role {
	case "cs", "ma":
		category = shipapi.DeviceCategoryTypeEnergyManagementSystem
		deviceType = model.DeviceTypeTypeEnergyManagementSystem
		entityType = model.EntityTypeTypeCEM
	case "eg":
		category = shipapi.DeviceCategoryTypeGridConnectionHub
		deviceType = model.DeviceTypeTypeElectricitySupplySystem
		entityType = model.EntityTypeTypeGridGuard
	case "mu":
		category = shipapi.DeviceCategoryTypeInverter
		deviceType = model.DeviceTypeTypeInverter
		entityType = model.EntityTypeTypeInverter
	case "gcp":
		category = shipapi.DeviceCategoryTypeMetering
		deviceType = model.DeviceTypeTypeElectricitySupplySystem
		entityType = model.EntityTypeTypeGridConnectionPointOfPremises
	default:
		return nil, fmt.Errorf("unknown role %q", role)
	}

	serial := fmt.Sprintf("%s-%s-%d", Name, role, port)
	certificate, err := cert.CreateCertificate("Interop", "Interop", "DE", serial)
	if err != nil {
		return nil, err
	}

	configuration, err := api.NewConfiguration(
		"Interop", "Interop", role, serial,
		[]shipapi.DeviceCategoryType{category}, deviceType,
		[]model.EntityTypeType{entityType},
		port, certificate, 4*time.Second,
		shipapi.NewPairingConfig(shipapi.PairingModeAnnouncer, nil), nil)
	if err != nil {
		return nil, err
	}
	configuration.SetAlternateIdentifier(serial)

	n := &Node{connected: make(map[string]bool)}
	n.svc = service.NewService(configuration, n)
	n.svc.SetLogging(n)

	if err := n.svc.Setup(); err != nil {
		return nil, err
	}

	entity := n.svc.LocalDevice().EntityForType(entityType)
	source := model.MeasurementValueSourceTypeMeasuredValue
	measured := &source

	var useCases []api.UseCaseInterface

	switch role {
	case "cs":
		n.csLPC = cslpc.NewLPC(entity, n.approve, true)
		n.csLPP = cslpp.NewLPP(entity, n.approve, true)
		useCases = []api.UseCaseInterface{n.csLPC, n.csLPP}
	case "eg":
		n.egLPC = eglpc.NewLPC(entity, nil)
		n.egLPP = eglpp.NewLPP(entity, nil)
		useCases = []api.UseCaseInterface{n.egLPC, n.egLPP}
	case "ma":
		n.maMPC = mampc.NewMPC(entity, nil)
		n.maMGCP = mamgcp.NewMGCP(entity, nil)
		useCases = []api.UseCaseInterface{n.maMPC, n.maMGCP}
	case "mu":
		perPhase := mumpc.PhaseMeasurementSourceMap{phaseA: measured, phaseB: measured, phaseC: measured}
		n.muMPC, err = mumpc.NewMPC(entity, nil,
			&mumpc.MonitorPowerConfig{
				ConnectedPhases:     model.ElectricalConnectionPhaseNameTypeAbc,
				ValueSourceTotal:    measured,
				ValueSourcePerPhase: perPhase,
			},
			&mumpc.MonitorEnergyConfig{ValueSourceProduction: measured, ValueSourceConsumption: measured},
			&mumpc.MonitorCurrentConfig{ValueSourcePerPhase: perPhase},
			&mumpc.MonitorVoltageConfig{ValueSourcePerPhase: perPhase},
			&mumpc.MonitorFrequencyConfig{ValueSource: measured},
		)
		useCases = []api.UseCaseInterface{n.muMPC}
	case "gcp":
		n.gcpMGCP, err = gcpmgcp.NewMGCP(entity, nil,
			&gcpmgcp.MonitorPvFeedInPowerLimitationFactorConfig{},
			&gcpmgcp.MonitorPowerConfig{ValueSource: measured},
			&gcpmgcp.MonitorEnergyConfig{ValueSourceProduction: measured, ValueSourceConsumption: measured},
			&gcpmgcp.MonitorCurrentConfig{ValueSourcePhaseA: measured, ValueSourcePhaseB: measured, ValueSourcePhaseC: measured},
			&gcpmgcp.MonitorVoltageConfig{ValueSourcePhaseA: measured, ValueSourcePhaseB: measured, ValueSourcePhaseC: measured},
			&gcpmgcp.MonitorFrequencyConfig{ValueSource: measured},
		)
		useCases = []api.UseCaseInterface{n.gcpMGCP}
	}
	if err != nil {
		return nil, err
	}

	for _, uc := range useCases {
		if err := n.svc.AddUseCase(uc); err != nil {
			return nil, err
		}
	}

	if role == "cs" {
		// initial server data, as examples/hems does
		err = errors.Join(
			n.csLPC.SetConsumptionNominalMax(32000),
			n.csLPC.SetConsumptionLimit(ucapi.LoadLimit{Value: 4200, IsChangeable: true}),
			n.csLPC.SetFailsafeConsumptionActivePowerLimit(4200, true),
			n.csLPC.SetFailsafeDurationMinimum(2*time.Hour, true),
			n.csLPP.SetProductionNominalMax(10000),
			n.csLPP.SetProductionLimit(ucapi.LoadLimit{Value: -10000, IsChangeable: true}),
			n.csLPP.SetFailsafeProductionActivePowerLimit(4200, true),
			n.csLPP.SetFailsafeDurationMinimum(2*time.Hour, true),
		)
	}

	return n, err
}

// SKI returns the local subject key identifier.
func (n *Node) SKI() string { return n.svc.LocalService().SKI() }

// Trust allows connections with the service identified by ski.
func (n *Node) Trust(ski string) {
	n.svc.RegisterRemoteService(shipapi.NewServiceIdentity(ski, "", ""))
}

func (n *Node) Start() error { return n.svc.Start() }

func (n *Node) Shutdown() { n.svc.Shutdown() }

// Disconnect closes the connection to ski; the stacks reconnect on their own.
func (n *Node) Disconnect(ski string) {
	n.svc.DisconnectService(shipapi.NewServiceIdentity(ski, "", ""), "interop churn")
}

// Connected reports whether the SHIP connection to ski is established.
func (n *Node) Connected(ski string) bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.connected[ski]
}

// Ready reports whether the remote peer offers the client use case uc.
func (n *Node) Ready(uc string) bool {
	_, err := n.remote(uc)
	return err == nil
}

// remote returns the remote entity the client use case uc talks to.
func (n *Node) remote(uc string) (spineapi.EntityRemoteInterface, error) {
	var base api.UseCaseInterface
	switch {
	case uc == "lpc" && n.egLPC != nil:
		base = n.egLPC
	case uc == "lpp" && n.egLPP != nil:
		base = n.egLPP
	case uc == "mpc" && n.maMPC != nil:
		base = n.maMPC
	case uc == "mgcp" && n.maMGCP != nil:
		base = n.maMGCP
	default:
		return nil, fmt.Errorf("no client use case %q", uc)
	}

	for _, e := range base.RemoteEntitiesScenarios() {
		if len(e.Scenarios) > 0 {
			return e.Entity, nil
		}
	}
	return nil, fmt.Errorf("%s: no remote entity", uc)
}

// DenyWrites makes cs deny incoming writes instead of approving them.
func (n *Node) DenyWrites(deny bool) { n.deny.Store(deny) }

// approve answers every pending write, whatever event triggered it.
func (n *Node) approve(string, spineapi.DeviceRemoteInterface, spineapi.EntityRemoteInterface, api.EventType) {
	ok := !n.deny.Load()
	for counter := range n.csLPC.PendingConsumptionLimits() {
		n.csLPC.ApproveOrDenyConsumptionLimit(counter, ok, "")
	}
	for counter := range n.csLPC.PendingDeviceConfigurations() {
		n.csLPC.ApproveOrDenyDeviceConfiguration(counter, ok, "")
	}
	for counter := range n.csLPP.PendingProductionLimits() {
		n.csLPP.ApproveOrDenyProductionLimit(counter, ok, "")
	}
	for counter := range n.csLPP.PendingDeviceConfigurations() {
		n.csLPP.ApproveOrDenyDeviceConfiguration(counter, ok, "")
	}
}

// Limit returns the limit of uc (lpc or lpp): the local one on cs, the remote view on eg.
func (n *Node) Limit(uc string) (float64, bool, time.Duration, error) {
	var (
		l   ucapi.LoadLimit
		err error
	)

	switch {
	case uc == "lpc" && n.csLPC != nil:
		l, err = n.csLPC.ConsumptionLimit()
	case uc == "lpp" && n.csLPP != nil:
		l, err = n.csLPP.ProductionLimit()
	default:
		var entity spineapi.EntityRemoteInterface
		if entity, err = n.remote(uc); err != nil {
			return 0, false, 0, err
		}
		if uc == "lpc" {
			l, err = n.egLPC.ConsumptionLimit(entity)
		} else {
			l, err = n.egLPP.ProductionLimit(entity)
		}
	}

	return l.Value, l.IsActive, l.Duration, err
}

// SetLimit changes the limit of uc locally on cs.
func (n *Node) SetLimit(uc string, value float64, active bool) error {
	l := ucapi.LoadLimit{Value: value, IsActive: active, IsChangeable: true}
	if uc == "lpc" {
		return n.csLPC.SetConsumptionLimit(l)
	}
	return n.csLPP.SetProductionLimit(l)
}

// WriteLimit sends a limit from eg and waits for the result of the write.
func (n *Node) WriteLimit(uc string, value float64, active bool, duration time.Duration) error {
	entity, err := n.remote(uc)
	if err != nil {
		return err
	}

	res := make(chan error, 1)
	cb := func(result model.ResultDataType, _ model.MsgCounterType) {
		var err error
		if result.ErrorNumber == nil || *result.ErrorNumber != model.ErrorNumberTypeNoError {
			err = fmt.Errorf("write rejected: %+v", result)
		}
		select {
		case res <- err:
		default:
		}
	}

	l := ucapi.LoadLimit{Value: value, IsActive: active, Duration: duration}
	if uc == "lpc" {
		_, err = n.egLPC.WriteConsumptionLimit(entity, l, cb)
	} else {
		_, err = n.egLPP.WriteProductionLimit(entity, l, cb)
	}
	if err != nil {
		return err
	}

	select {
	case err := <-res:
		return err
	case <-time.After(10 * time.Second):
		return errors.New("write result timeout")
	}
}

// Failsafe returns failsafe power and minimum duration of uc: local on cs, remote view on eg.
func (n *Node) Failsafe(uc string) (float64, time.Duration, error) {
	var (
		power    float64
		duration time.Duration
		err1     error
		err2     error
	)

	switch {
	case uc == "lpc" && n.csLPC != nil:
		power, _, err1 = n.csLPC.FailsafeConsumptionActivePowerLimit()
		duration, _, err2 = n.csLPC.FailsafeDurationMinimum()
	case uc == "lpp" && n.csLPP != nil:
		power, _, err1 = n.csLPP.FailsafeProductionActivePowerLimit()
		duration, _, err2 = n.csLPP.FailsafeDurationMinimum()
	default:
		entity, err := n.remote(uc)
		if err != nil {
			return 0, 0, err
		}
		if uc == "lpc" {
			power, err1 = n.egLPC.FailsafeConsumptionActivePowerLimit(entity)
			duration, err2 = n.egLPC.FailsafeDurationMinimum(entity)
		} else {
			power, err1 = n.egLPP.FailsafeProductionActivePowerLimit(entity)
			duration, err2 = n.egLPP.FailsafeDurationMinimum(entity)
		}
	}

	return power, duration, errors.Join(err1, err2)
}

// WriteFailsafe sends failsafe power and minimum duration from eg.
func (n *Node) WriteFailsafe(uc string, power float64, duration time.Duration) error {
	entity, err := n.remote(uc)
	if err != nil {
		return err
	}

	var err1, err2 error
	if uc == "lpc" {
		_, err1 = n.egLPC.WriteFailsafeConsumptionActivePowerLimit(entity, power, nil)
		_, err2 = n.egLPC.WriteFailsafeDurationMinimum(entity, duration, nil)
	} else {
		_, err1 = n.egLPP.WriteFailsafeProductionActivePowerLimit(entity, power, nil)
		_, err2 = n.egLPP.WriteFailsafeDurationMinimum(entity, duration, nil)
	}
	return errors.Join(err1, err2)
}

// NominalMax returns the nominal maximum of uc: local on cs, remote view on eg.
func (n *Node) NominalMax(uc string) (float64, error) {
	switch {
	case uc == "lpc" && n.csLPC != nil:
		return n.csLPC.ConsumptionNominalMax()
	case uc == "lpp" && n.csLPP != nil:
		return n.csLPP.ProductionNominalMax()
	}

	entity, err := n.remote(uc)
	if err != nil {
		return 0, err
	}
	if uc == "lpc" {
		return n.egLPC.ConsumptionNominalMax(entity)
	}
	return n.egLPP.ProductionNominalMax(entity)
}

// HeartbeatOK reports whether the peer's heartbeat for uc arrived in time.
func (n *Node) HeartbeatOK(uc string) bool {
	switch {
	case uc == "lpc" && n.csLPC != nil:
		return n.csLPC.IsHeartbeatWithinDuration()
	case uc == "lpp" && n.csLPP != nil:
		return n.csLPP.IsHeartbeatWithinDuration()
	}

	entity, err := n.remote(uc)
	if err != nil {
		return false
	}
	if uc == "lpc" {
		return n.egLPC.IsHeartbeatWithinDuration(entity)
	}
	return n.egLPP.IsHeartbeatWithinDuration(entity)
}

// SetPower publishes only the total power of the server use case uc, as a partial update.
func (n *Node) SetPower(uc string, v float64) error {
	if uc == "mpc" {
		return n.muMPC.Update(n.muMPC.UpdateDataPowerTotal(v, nil, nil))
	}
	return n.gcpMGCP.Update(n.gcpMGCP.UpdateDataPowerTotal(v, nil, nil))
}

// SetMeasurements publishes v (W, Wh, A, V, Hz derived from it) on the server use case uc.
func (n *Node) SetMeasurements(uc string, v float64) error {
	switch {
	case uc == "mpc" && n.muMPC != nil:
		m := n.muMPC
		return m.Update(
			m.UpdateDataPowerTotal(v, nil, nil),
			m.UpdateDataPowerPhaseA(v+1, nil, nil),
			m.UpdateDataPowerPhaseB(v+2, nil, nil),
			m.UpdateDataPowerPhaseC(v+3, nil, nil),
			m.UpdateDataEnergyConsumed(v+4, nil, nil, nil, nil),
			m.UpdateDataEnergyProduced(v+5, nil, nil, nil, nil),
			m.UpdateDataCurrentPhaseA(v+6, nil, nil),
			m.UpdateDataCurrentPhaseB(v+7, nil, nil),
			m.UpdateDataCurrentPhaseC(v+8, nil, nil),
			m.UpdateDataVoltagePhaseA(v+9, nil, nil),
			m.UpdateDataVoltagePhaseB(v+10, nil, nil),
			m.UpdateDataVoltagePhaseC(v+11, nil, nil),
			m.UpdateDataFrequency(v+12, nil, nil),
		)
	case uc == "mgcp" && n.gcpMGCP != nil:
		m := n.gcpMGCP
		return m.Update(
			m.UpdateDataPowerTotal(v, nil, nil),
			m.UpdateDataPowerLimitationFactor(0.7),
			m.UpdateDataEnergyConsumed(v+4, nil, nil, nil, nil),
			m.UpdateDataEnergyFeedIn(v+5, nil, nil, nil, nil),
			m.UpdateDataCurrentPhaseA(v+6, nil, nil),
			m.UpdateDataCurrentPhaseB(v+7, nil, nil),
			m.UpdateDataCurrentPhaseC(v+8, nil, nil),
			m.UpdateDataVoltagePhaseA(v+9, nil, nil),
			m.UpdateDataVoltagePhaseB(v+10, nil, nil),
			m.UpdateDataVoltagePhaseC(v+11, nil, nil),
			m.UpdateDataFrequency(v+12, nil, nil),
		)
	}
	return fmt.Errorf("no server use case %q", uc)
}

// Measurements reads every data point of uc: local on mu and gcp, the remote view on ma.
// A data point that cannot be read is reported as "<key>.err".
func (n *Node) Measurements(uc string) map[string]string {
	out := make(map[string]string)

	val := func(key string) func(float64, error) {
		return func(v float64, err error) {
			if err != nil {
				out[key+".err"] = err.Error()
				return
			}
			out[key] = fmt.Sprintf("%.3f", v)
		}
	}
	phases := func(key string) func(map[model.ElectricalConnectionPhaseNameType]float64, error) {
		return func(v map[model.ElectricalConnectionPhaseNameType]float64, err error) {
			if err != nil {
				out[key+".err"] = err.Error()
				return
			}
			for phase, f := range v {
				out[key+"."+string(phase)] = fmt.Sprintf("%.3f", f)
			}
		}
	}

	switch {
	case uc == "mpc" && n.muMPC != nil:
		m := n.muMPC
		val("power")(m.Power())
		phases("power")(m.PowerPerPhase())
		val("consumed")(m.EnergyConsumed())
		val("produced")(m.EnergyProduced())
		phases("current")(m.CurrentPerPhase())
		phases("voltage")(m.VoltagePerPhase())
		val("frequency")(m.Frequency())
	case uc == "mgcp" && n.gcpMGCP != nil:
		m := n.gcpMGCP
		val("power")(m.PowerTotal())
		val("factor")(m.PowerLimitationFactor())
		val("consumed")(m.EnergyConsumed())
		val("produced")(m.EnergyFeedIn())
		phases("current")(m.CurrentPerPhase())
		phases("voltage")(m.VoltagePerPhase())
		val("frequency")(m.Frequency())
	default:
		e, err := n.remote(uc)
		if err != nil {
			out["remote.err"] = err.Error()
			return out
		}
		if uc == "mpc" {
			m := n.maMPC
			val("power")(m.Power(e))
			phases("power")(m.PowerPerPhase(e))
			val("consumed")(m.EnergyConsumed(e))
			val("produced")(m.EnergyProduced(e))
			phases("current")(m.CurrentPerPhase(e))
			phases("voltage")(m.VoltagePerPhase(e))
			val("frequency")(m.Frequency(e))
		} else {
			m := n.maMGCP
			val("power")(m.Power(e))
			val("factor")(m.PowerLimitationFactor(e))
			val("consumed")(m.EnergyConsumed(e))
			val("produced")(m.EnergyFeedIn(e))
			phases("current")(m.CurrentPerPhase(e))
			phases("voltage")(m.VoltagePerPhase(e))
			val("frequency")(m.Frequency(e))
		}
	}

	return out
}

// api.ServiceReaderInterface

func (n *Node) RemoteServiceConnected(_ api.ServiceInterface, identity shipapi.ServiceIdentity) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.connected[identity.SKI] = true
}

func (n *Node) RemoteServiceDisconnected(_ api.ServiceInterface, identity shipapi.ServiceIdentity) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.connected[identity.SKI] = false
}

func (n *Node) VisibleRemoteMdnsServicesUpdated(api.ServiceInterface, []shipapi.RemoteMdnsService) {}
func (n *Node) ServiceUpdated(shipapi.ServiceIdentity)                                             {}
func (n *Node) ServicePairingDetailUpdate(shipapi.ServiceIdentity, *shipapi.ConnectionStateDetail) {
}
func (n *Node) AllowWaitingForTrust(shipapi.ServiceIdentity) bool                             { return true }
func (n *Node) ServiceAutoTrusted(api.ServiceInterface, shipapi.ServiceIdentity)              {}
func (n *Node) ServiceAutoTrustFailed(api.ServiceInterface, shipapi.ServiceIdentity, error)   {}
func (n *Node) ServiceAutoTrustRemoved(api.ServiceInterface, shipapi.ServiceIdentity, string) {}

// LogErrors prints the stack's error log; all other levels stay silent.
var LogErrors bool

func (n *Node) Trace(...any)          {}
func (n *Node) Tracef(string, ...any) {}
func (n *Node) Debug(...any)          {}
func (n *Node) Debugf(string, ...any) {}
func (n *Node) Info(...any)           {}
func (n *Node) Infof(string, ...any)  {}
func (n *Node) Error(args ...any) {
	if LogErrors {
		fmt.Println(append([]any{Name, "ERROR"}, args...)...)
	}
}
func (n *Node) Errorf(format string, args ...any) {
	n.Error(fmt.Sprintf(format, args...))
}
