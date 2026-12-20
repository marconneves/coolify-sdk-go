package coolify_sdk

import (
	"context"
	"errors"
	"net/url"

	client "github.com/marconneves/coolify-sdk-go/client"
)

// PrivateKeyInstance provides the Private Keys API.
type PrivateKeyInstance struct {
	client *client.Client
}

func keyPath(uuid string) string { return "security/keys/" + url.PathEscape(uuid) }

// List lists the private keys.
//
// GET /api/v1/security/keys
func (t *PrivateKeyInstance) List() (*[]PrivateKey, error) {
	return t.ListWithContext(context.Background())
}

// ListWithContext lists the private keys.
//
// GET /api/v1/security/keys
func (t *PrivateKeyInstance) ListWithContext(ctx context.Context) (*[]PrivateKey, error) {
	res := &[]PrivateKey{}
	if err := t.client.Do(ctx, "GET", "security/keys", nil, nil, res); err != nil {
		return nil, err
	}
	return res, nil
}

// Get gets a private key by UUID.
//
// GET /api/v1/security/keys/{uuid}
func (t *PrivateKeyInstance) Get(uuid string) (*PrivateKey, error) {
	return t.GetWithContext(context.Background(), uuid)
}

// GetWithContext gets a private key by UUID.
//
// GET /api/v1/security/keys/{uuid}
func (t *PrivateKeyInstance) GetWithContext(ctx context.Context, uuid string) (*PrivateKey, error) {
	if uuid == "" {
		return nil, errors.New("uuid is required")
	}
	res := &PrivateKey{}
	if err := t.client.Do(ctx, "GET", keyPath(uuid), nil, nil, res); err != nil {
		return nil, err
	}
	return res, nil
}

// CreatePrivateKeyResponse is the response of Create.
type CreatePrivateKeyResponse struct {
	UUID string `json:"uuid"`
}

// Create creates a private key and returns its UUID.
//
// POST /api/v1/security/keys
func (t *PrivateKeyInstance) Create(key *CreatePrivateKeyDTO) (*string, error) {
	return t.CreateWithContext(context.Background(), key)
}

// CreateWithContext creates a private key and returns its UUID.
//
// POST /api/v1/security/keys
func (t *PrivateKeyInstance) CreateWithContext(ctx context.Context, key *CreatePrivateKeyDTO) (*string, error) {
	res := &CreatePrivateKeyResponse{}
	if err := t.client.Do(ctx, "POST", "security/keys", nil, key, res); err != nil {
		return nil, err
	}
	return &res.UUID, nil
}

// Delete deletes a private key.
//
// DELETE /api/v1/security/keys/{uuid}
func (t *PrivateKeyInstance) Delete(uuid string) error {
	return t.DeleteWithContext(context.Background(), uuid)
}

// DeleteWithContext deletes a private key.
//
// DELETE /api/v1/security/keys/{uuid}
func (t *PrivateKeyInstance) DeleteWithContext(ctx context.Context, uuid string) error {
	if uuid == "" {
		return errors.New("uuid is required")
	}
	return t.client.Do(ctx, "DELETE", keyPath(uuid), nil, nil, nil)
}

// Update updates a private key. An update with no field set is a no-op.
//
// PATCH /api/v1/security/keys/{uuid}
func (t *PrivateKeyInstance) Update(uuid string, privateKey *UpdatePrivateKeyDTO) error {
	return t.UpdateWithContext(context.Background(), uuid, privateKey)
}

// UpdateWithContext updates a private key. An update with no field set is a no-op.
//
// PATCH /api/v1/security/keys/{uuid}
func (t *PrivateKeyInstance) UpdateWithContext(ctx context.Context, uuid string, privateKey *UpdatePrivateKeyDTO) error {
	if uuid == "" {
		return errors.New("uuid is required")
	}
	empty, err := client.IsEmptyJSONObject(privateKey)
	if err != nil {
		return err
	}
	if empty {
		return nil
	}
	return t.client.Do(ctx, "PATCH", keyPath(uuid), nil, privateKey, nil)
}
