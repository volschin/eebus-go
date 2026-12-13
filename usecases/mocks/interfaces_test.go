package mocks_test

import (
	"github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/eebus-go/usecases/mocks"
)

// Fails to compile when a mock drifts from its interface; regenerate with mockery.
var (
	_ api.CaCDSFInterface         = (*mocks.CaCDSFInterface)(nil)
	_ api.CaCDTInterface          = (*mocks.CaCDTInterface)(nil)
	_ api.CaCRCSFInterface        = (*mocks.CaCRCSFInterface)(nil)
	_ api.CaCRCTInterface         = (*mocks.CaCRCTInterface)(nil)
	_ api.CaCRHSFInterface        = (*mocks.CaCRHSFInterface)(nil)
	_ api.CaCRHTInterface         = (*mocks.CaCRHTInterface)(nil)
	_ api.CemCEVCInterface        = (*mocks.CemCEVCInterface)(nil)
	_ api.CemEVCCInterface        = (*mocks.CemEVCCInterface)(nil)
	_ api.CemEVCEMInterface       = (*mocks.CemEVCEMInterface)(nil)
	_ api.CemEVSECCInterface      = (*mocks.CemEVSECCInterface)(nil)
	_ api.CemEVSOCInterface       = (*mocks.CemEVSOCInterface)(nil)
	_ api.CemOHPCFInterface       = (*mocks.CemOHPCFInterface)(nil)
	_ api.CemOPEVInterface        = (*mocks.CemOPEVInterface)(nil)
	_ api.CemOSCEVInterface       = (*mocks.CemOSCEVInterface)(nil)
	_ api.CemPODFInterface        = (*mocks.CemPODFInterface)(nil)
	_ api.CemVABDInterface        = (*mocks.CemVABDInterface)(nil)
	_ api.CemVAPDInterface        = (*mocks.CemVAPDInterface)(nil)
	_ api.CsLPCInterface          = (*mocks.CsLPCInterface)(nil)
	_ api.CsLPPInterface          = (*mocks.CsLPPInterface)(nil)
	_ api.EgLPCInterface          = (*mocks.EgLPCInterface)(nil)
	_ api.EgLPPInterface          = (*mocks.EgLPPInterface)(nil)
	_ api.GcpMGCPInterface        = (*mocks.GcpMGCPInterface)(nil)
	_ api.MaMDSFInterface         = (*mocks.MaMDSFInterface)(nil)
	_ api.MaMDTInterface          = (*mocks.MaMDTInterface)(nil)
	_ api.MaMGCPInterface         = (*mocks.MaMGCPInterface)(nil)
	_ api.MaMOTInterface          = (*mocks.MaMOTInterface)(nil)
	_ api.MaMPCInterface          = (*mocks.MaMPCInterface)(nil)
	_ api.MaMRCSFInterface        = (*mocks.MaMRCSFInterface)(nil)
	_ api.MaMRHSFInterface        = (*mocks.MaMRHSFInterface)(nil)
	_ api.MaMRTInterface          = (*mocks.MaMRTInterface)(nil)
	_ api.MuMPCInterface          = (*mocks.MuMPCInterface)(nil)
	_ api.UpdateConfigurationData = (*mocks.UpdateConfigurationData)(nil)
	_ api.UpdateData              = (*mocks.UpdateData)(nil)
	_ api.UpdateMeasurementData   = (*mocks.UpdateMeasurementData)(nil)
)
