package usecase

import (
	"context"
	"crypto/sha256"
	"errors"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"

	db "github.com/LiquidCats/libraries/db/v3/postgres"
	"github.com/LiquidCats/paw/internal/kernel/domain/errorsx"
	"github.com/LiquidCats/paw/internal/modules/tower/internal/adapter/inbound/data/postgres"
	"github.com/LiquidCats/paw/pkg/clock"
	"github.com/LiquidCats/paw/pkg/fingerprint"
	api "github.com/LiquidCats/paw/pkg/paw/v1"
	common "github.com/LiquidCats/paw/pkg/paw/v1/common/v1"
)

type creationStore struct {
	postgres.Querier
	tower    postgres.CreateTowerParams
	version  postgres.CreateTowerVersionParams
	activity postgres.CreateActivityParams
	vote     postgres.CreateVoteParams
	voteErr  error
}

func (s *creationStore) Transactional(ctx context.Context, fn func(context.Context, postgres.Querier) error, _ ...db.TxOption) error {
	return fn(ctx, s)
}
func (s *creationStore) CreateTower(_ context.Context, v postgres.CreateTowerParams) error {
	s.tower = v
	return nil
}
func (s *creationStore) CreateTowerVersion(_ context.Context, v postgres.CreateTowerVersionParams) error {
	s.version = v
	return nil
}
func (s *creationStore) CreateActivity(_ context.Context, v postgres.CreateActivityParams) error {
	s.activity = v
	return nil
}
func (s *creationStore) CreateVote(_ context.Context, v postgres.CreateVoteParams) error {
	s.vote = v
	return s.voteErr
}
func (s *creationStore) ListVotesByActivityID(_ context.Context, id uuid.UUID) ([]postgres.Vote, error) {
	if id != s.vote.ActivityID {
		return nil, nil
	}
	return []postgres.Vote{{ID: uuid.NewV7()}}, nil
}

type creationPolicer struct {
	api.PolicerServiceClient
	verdict *common.SignedPayload
}

func (p creationPolicer) Decide(context.Context, *api.DecideRequest, ...grpc.CallOption) (*api.DecideResponse, error) {
	return &api.DecideResponse{Verdict: p.verdict}, nil
}

type creationNotary struct {
	api.NotaryServiceClient
	response *api.CreateTowerResponse
}

func (n creationNotary) CreateTower(context.Context, *api.CreateTowerRequest, ...grpc.CallOption) (*api.CreateTowerResponse, error) {
	return n.response, nil
}

func TestCreateTowerExecute(t *testing.T) {
	ctx := t.Context()
	id, user := uuid.NewV7(), uuid.NewV7()
	req := &common.CreateTowerRequest{Type: common.ActivityType_ACTIVITY_TYPE_CREATE_TOWER, Params: &common.CreateTowerParams{TowerName: "Tower"}, IssuedAtMs: 123}
	signed := &common.StampedBody{Body: []byte("body"), Stamp: &common.Stamp{Kind: &common.Stamp_Webauthn{Webauthn: &common.WebAuthnStamp{
		CredentialId: []byte("id"), AuthenticatorData: []byte{255}, ClientDataJson: []byte("{}"), Signature: []byte{1},
	}}}}
	ruling := &common.Ruling{ActivityBody: signed.Body, ActivityType: req.Type, Outcome: common.Outcome_OUTCOME_ALLOW, InitiatorUserId: user.String()}
	payload, err := proto.Marshal(ruling)
	require.NoError(t, err)
	verdict := &common.SignedPayload{Type: common.ProofType_PROOF_TYPE_POLICY_OUTCOME, Payload: payload}
	data, err := proto.Marshal(&common.Tower{Id: id.String(), Name: "Tower", AdminQuorum: 1, Version: 1, Credentials: []*common.Tower_Credential{
		{Id: "id", TowerId: id.String(), UserId: user.String(), Type: common.CredentialType_CREDENTIAL_TYPE_PASSKEY, Value: []byte("key")},
	}})
	require.NoError(t, err)
	digest := sha256.Sum256(data)
	proof, err := proto.Marshal(&common.Notarization{OrganizationId: id.String(), OrganizationDigest: digest[:]})
	require.NoError(t, err)
	result := &common.CreateTowerResult{TowerId: id.String(), UserId: user.String(), CredentialId: "id"}
	response := &api.CreateTowerResponse{
		Tower:  &common.NotarizedTower{Organization: data, Notarization: &common.SignedPayload{Type: common.ProofType_PROOF_TYPE_NOTARIZATION, Payload: proof, Signature: []byte("sig"), QuorumPublicKey: []byte("quorum")}},
		Result: &common.Result{Kind: &common.Result_CreateTower{CreateTower: result}},
	}
	store := &creationStore{}
	uc := NewCreateTower("tower", nil, clock.NewClock(), fingerprint.NewSHA512(), store, creationPolicer{verdict: verdict}, creationNotary{response: response})
	got, err := uc.Execute(ctx, req, signed)
	require.NoError(t, err)
	require.Equal(t, postgres.CreateTowerParams{TowerID: id, Name: "Tower", AdminQuorum: 1}, store.tower)
	require.Equal(t, digest[:], store.version.Digest)
	require.Nil(t, store.version.PreviousDigest)
	require.Equal(t, store.activity.ActivityID, store.version.ActivityID)
	require.Nil(t, store.activity.Failure)
	require.Equal(t, store.activity.ActivityID, store.vote.VoteActivityID)
	require.Equal(t, user, store.vote.UserID)
	require.Equal(t, "VOTE_CHOICE_APPROVE", store.vote.Choice)
	require.Equal(t, "SIGNATURE_TYPE_WEBAUTHN", store.vote.Scheme)
	require.Equal(t, []byte("key"), store.vote.PublicKey)
	require.Equal(t, store.activity.ActivityID.String(), got.Id)
	require.Len(t, got.Votes, 1)
	require.Equal(t, "authenticator_data=_w&client_data_json=e30&post_body=Ym9keQ", got.Votes[0].Message)
	require.Equal(t, string(store.vote.Message), got.Votes[0].Message)
	store.voteErr = errors.New("insert failed")
	_, err = uc.Execute(ctx, req, signed)
	require.ErrorIs(t, err, store.voteErr)
	response.Tower.Organization = append(data, 0x60, 0x01)
	_, err = uc.Execute(ctx, req, signed)
	require.ErrorIs(t, err, errorsx.ErrNotarizationFailed.Err())
	response.Tower.Organization = data
	result.CredentialId = "missing"
	_, err = uc.Execute(ctx, req, signed)
	require.ErrorIs(t, err, errorsx.ErrNotarizationFailed.Err())
	ruling.Outcome = common.Outcome_OUTCOME_DENY_EXPLICIT
	verdict.Payload, err = proto.Marshal(ruling)
	require.NoError(t, err)
	_, err = uc.Execute(ctx, req, signed)
	require.ErrorIs(t, err, errorsx.ErrActivityRejected.Err())
}
