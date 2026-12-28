package usecase

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"time"
	"uuid"

	"github.com/rotisserie/eris"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/LiquidCats/paw/internal/kernel/domain/errorsx"
	"github.com/LiquidCats/paw/internal/kernel/ports"
	"github.com/LiquidCats/paw/internal/modules/tower/internal/adapter/inbound/data/postgres"
	pawv1 "github.com/LiquidCats/paw/pkg/paw/v1"
	commonv1 "github.com/LiquidCats/paw/pkg/paw/v1/common/v1"
)

type CreateTower struct {
	appName       string
	logger        ports.Logger
	clock         ports.Clock
	fingerprinter ports.Fingerprinter
	txManager     ports.Transactioner[postgres.Querier]

	policer pawv1.PolicerServiceClient
	notary  pawv1.NotaryServiceClient
}

func NewCreateTower(
	appName string,
	logger ports.Logger,
	clock ports.Clock,
	fingerprinter ports.Fingerprinter,
	txManager ports.Transactioner[postgres.Querier],
	policer pawv1.PolicerServiceClient,
	notary pawv1.NotaryServiceClient,
) *CreateTower {
	return &CreateTower{
		logger:        logger,
		clock:         clock,
		txManager:     txManager,
		fingerprinter: fingerprinter,
		appName:       appName,
		policer:       policer,
		notary:        notary,
	}
}

func (uc *CreateTower) Execute( // nolint:gocyclo
	ctx context.Context,
	req *commonv1.CreateTowerRequest,
	signed *commonv1.StampedBody,
) (*pawv1.ActivityResponse, error) {
	stamp := signed.GetStamp().GetWebauthn()
	if req.GetType() != commonv1.ActivityType_ACTIVITY_TYPE_CREATE_TOWER || req.GetParams() == nil ||
		len(signed.GetBody()) == 0 || len(stamp.GetCredentialId()) == 0 || len(stamp.GetAuthenticatorData()) == 0 ||
		len(stamp.GetClientDataJson()) == 0 || len(stamp.GetSignature()) == 0 {
		return nil, errorsx.ErrInvalidActivity.Err()
	}

	decideResp, err := uc.policer.Decide(ctx, &pawv1.DecideRequest{Activity: signed})
	if err != nil {
		st := errorsx.ErrInvalidActivity
		st, _ = st.WithDetails(&errdetails.ErrorInfo{
			Reason: err.Error(),
			Domain: uc.appName,
		})

		return nil, st.Err()
	}

	verdict := decideResp.GetVerdict()
	ruling := &commonv1.Ruling{}
	if verdict.GetType() != commonv1.ProofType_PROOF_TYPE_POLICY_OUTCOME ||
		proto.Unmarshal(verdict.GetPayload(), ruling) != nil || ruling.GetActivityType() != req.GetType() ||
		!bytes.Equal(ruling.GetActivityBody(), signed.GetBody()) {
		return nil, errorsx.ErrInvalidActivity.Err()
	}
	if ruling.GetOutcome() != commonv1.Outcome_OUTCOME_ALLOW {
		return nil, errorsx.ErrActivityRejected.Err()
	}
	userID, err := uuid.Parse(ruling.GetInitiatorUserId())
	if err != nil {
		return nil, errorsx.ErrInvalidActivity.Err()
	}

	createTowerResp, err := uc.notary.CreateTower(ctx, &pawv1.CreateTowerRequest{Verdict: verdict})
	if err != nil {
		st := errorsx.ErrNotarizationFailed
		st, _ = st.WithDetails(&errdetails.ErrorInfo{
			Reason: err.Error(),
			Domain: uc.appName,
		})

		return nil, st.Err()
	}

	data := createTowerResp.GetTower().GetOrganization()
	proof := createTowerResp.GetTower().GetNotarization()
	result := createTowerResp.GetResult().GetCreateTower()
	tower := &commonv1.Tower{}
	if err := proto.Unmarshal(data, tower); err != nil { // nolint:govet
		return nil, errorsx.ErrUnmarshalTower.Err()
	}
	towerID, err := uuid.Parse(tower.GetId())
	if err != nil || tower.GetVersion() != 1 || len(tower.GetPreviousDigest()) != 0 ||
		result.GetTowerId() != tower.GetId() || result.GetUserId() != ruling.GetInitiatorUserId() ||
		result.GetCredentialId() == "" || proof.GetType() != commonv1.ProofType_PROOF_TYPE_NOTARIZATION ||
		len(proof.GetPayload()) == 0 || len(proof.GetQuorumPublicKey()) == 0 || len(proof.GetSignature()) == 0 {
		return nil, errorsx.ErrNotarizationFailed.Err()
	}

	towerDigest := sha256.Sum256(data)
	attestation := &commonv1.Notarization{}
	if proto.Unmarshal(proof.GetPayload(), attestation) != nil ||
		attestation.GetOrganizationId() != tower.GetId() ||
		!bytes.Equal(attestation.GetOrganizationDigest(), towerDigest[:]) {
		return nil, errorsx.ErrNotarizationFailed.Err()
	}

	var publicKey []byte
	for _, credential := range tower.GetCredentials() {
		if credential.GetId() == result.GetCredentialId() && credential.GetUserId() == result.GetUserId() &&
			credential.GetTowerId() == tower.GetId() && credential.GetType() == commonv1.CredentialType_CREDENTIAL_TYPE_PASSKEY {
			publicKey = credential.GetValue()
			break
		}
	}
	if len(publicKey) == 0 {
		return nil, errorsx.ErrNotarizationFailed.Err()
	}

	paramsBytes, err := protojson.Marshal(req.GetParams())
	if err != nil {
		return nil, eris.Wrap(err, "create tower: marshal params")
	}

	resultBytes, err := protojson.Marshal(result)
	if err != nil {
		return nil, eris.Wrap(err, "create tower: marshal result")
	}

	encode := base64.RawURLEncoding.EncodeToString
	message := "authenticator_data=" + encode(stamp.GetAuthenticatorData()) +
		"&client_data_json=" + encode(stamp.GetClientDataJson()) + "&post_body=" + encode(signed.GetBody())
	now := uc.clock.Now()
	activityID := uuid.NewV7()
	fingerprint := uc.fingerprinter.Compute(signed.GetBody())
	var vote postgres.Vote
	err = uc.txManager.Transactional(ctx, func(ctx context.Context, q postgres.Querier) error {
		err := q.CreateTower(ctx, postgres.CreateTowerParams{ // nolint:govet
			TowerID: towerID, Name: tower.GetName(), AdminQuorum: tower.GetAdminQuorum(),
		})
		if err != nil {
			return eris.Wrap(err, "create tower")
		}

		err = q.CreateTowerVersion(ctx, postgres.CreateTowerVersionParams{
			ID:                          towerID,
			Version:                     1,
			Digest:                      towerDigest[:],
			PreviousDigest:              nil,
			ActivityID:                  activityID,
			Data:                        data,
			NotarizationPayload:         proof.GetPayload(),
			NotarizationQuorumPublicKey: proof.GetQuorumPublicKey(),
			NotarizationSignature:       proof.GetSignature(),
		})

		if err != nil {
			st := errorsx.ErrPersistTowerVersion
			st, _ = st.WithDetails(&errdetails.ErrorInfo{
				Reason: err.Error(),
				Domain: uc.appName,
			})

			return st.Err()
		}

		err = q.CreateActivity(ctx, postgres.CreateActivityParams{
			ActivityID:  activityID,
			TowerID:     towerID,
			Status:      commonv1.ActivityStatus_ACTIVITY_STATUS_COMPLETED.String(),
			Type:        req.GetType().String(),
			Fingerprint: fingerprint,
			Params:      paramsBytes,
			Result:      resultBytes,
			Failure:     nil,
			IssueedAt:   time.UnixMilli(req.GetIssuedAtMs()),
			CreatedAt:   now,
			UpdatedAt:   now,
		})
		if err != nil {
			st := errorsx.ErrInvalidActivity
			st, _ = st.WithDetails(&errdetails.ErrorInfo{
				Reason: err.Error(),
				Domain: uc.appName,
			})

			return st.Err()
		}

		err = q.CreateVote(ctx, postgres.CreateVoteParams{
			ActivityID:     activityID,
			VoteActivityID: activityID,
			UserID:         userID,
			Choice:         "VOTE_CHOICE_APPROVE",
			Message:        []byte(message),
			PublicKey:      publicKey,
			Signature:      stamp.GetSignature(),
			Scheme:         "SIGNATURE_TYPE_WEBAUTHN",
		})
		if err != nil {
			return eris.Wrap(err, "create vote")
		}

		votes, err := q.ListVotesByActivityID(ctx, activityID) // nolint:govet
		if err != nil {
			return eris.Wrap(err, "list tower creation votes")
		}
		if len(votes) != 1 {
			return eris.Errorf("expected one tower creation vote, got %d", len(votes))
		}
		vote = votes[0]
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &pawv1.ActivityResponse{
		Id:         activityID.String(),
		TowerId:    towerID.String(),
		Status:     commonv1.ActivityStatus_ACTIVITY_STATUS_COMPLETED,
		Type:       req.GetType(),
		Parameters: &commonv1.Params{Kind: &commonv1.Params_CreateTower{CreateTower: req.GetParams()}},
		Result:     createTowerResp.GetResult(),
		Votes: []*pawv1.Vote{{
			Id:         vote.ID.String(),
			ActivityId: activityID.String(),
			UserId:     userID.String(),
			Choice:     commonv1.VoteSelection_VOTE_SELECTION_APPROVED,
			Message:    message,
			PublicKey:  encode(publicKey),
			Signature:  encode(stamp.GetSignature()),
			Scheme:     commonv1.StampScheme_STAMP_SCHEME_WEB_AUTHN.String(),
		}},
		Fingerprint: fingerprint,
		CreatedAtMs: now.UnixMilli(),
		UpdatedAtMs: now.UnixMilli(),
	}, nil
}
