package tout

import (
	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/stretchr/testify/assert"
)

func (s *CemTOUTSuite) Test_Public() {
	scope := model.ScopeTypeTypeIncentiveTableEnConsWithPoE

	_, err := s.sut.IncentiveTableDescription(scope)
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)

	_, err = s.sut.IncentiveTable(scope)
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)

	assert.Nil(s.T(), s.sut.RequestIncentiveTableUpdate(scope))

	// tariffs which are not offered
	sut := NewTOUT(s.sut.LocalEntity, nil, false)
	unsupported := model.ScopeTypeTypeIncentiveTableEnProdWithPoE
	_, err = sut.IncentiveTableDescription(unsupported)
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)
	_, err = sut.IncentiveTable(unsupported)
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)
	assert.ErrorIs(s.T(), sut.RequestIncentiveTableUpdate(unsupported), api.ErrDataNotAvailable)
}
