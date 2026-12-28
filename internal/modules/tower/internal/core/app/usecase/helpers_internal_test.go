package usecase

import (
	"testing"

	"github.com/stretchr/testify/suite"
	"google.golang.org/protobuf/proto"

	commonv1 "github.com/LiquidCats/paw/pkg/paw/v1/common/v1"
)

type HelpersSuite struct {
	suite.Suite
}

func TestHelpersSuite(t *testing.T) {
	suite.Run(t, new(HelpersSuite))
}

func (s *HelpersSuite) TestParamsMatchKind() {
	got, err := toParamsFromJson[*commonv1.CreateTowerParams]([]byte(`{"towerName":"tower"}`))
	s.Require().NoError(err)
	s.True(proto.Equal(&commonv1.Params{Kind: &commonv1.Params_CreateTower{
		CreateTower: &commonv1.CreateTowerParams{TowerName: "tower"},
	}}, got))

	got, err = toParamsFromJson[*commonv1.UpdateAdminQuorumParams]([]byte(`{"adminQuorum":2}`))
	s.Require().NoError(err)
	s.True(proto.Equal(&commonv1.Params{Kind: &commonv1.Params_UpdateAdminQuorum{
		UpdateAdminQuorum: &commonv1.UpdateAdminQuorumParams{AdminQuorum: 2},
	}}, got))
}

func (s *HelpersSuite) TestResultMatchesKind() {
	got, err := toResultFromJson[*commonv1.CreateTowerResult]([]byte(`{"towerId":"id"}`))
	s.Require().NoError(err)
	s.True(proto.Equal(&commonv1.Result{Kind: &commonv1.Result_CreateTower{
		CreateTower: &commonv1.CreateTowerResult{TowerId: "id"},
	}}, got))
}

func (s *HelpersSuite) TestErrors() {
	_, err := toParamsFromJson[*commonv1.CreateTowerParams]([]byte(`{`))
	s.Require().Error(err)

	_, err = toResultFromJson[*commonv1.CreateTowerResult]([]byte(`{`))
	s.Require().Error(err)

	_, err = toParamsFromJson[*commonv1.CreateTowerResult]([]byte(`{}`))
	s.Require().ErrorContains(err, "has no kind")
}
