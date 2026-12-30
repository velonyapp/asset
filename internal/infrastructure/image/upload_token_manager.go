package image

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strconv"
	"strings"
	"time"

	"github.com/velonyapp/asset/internal/application/port"
	"github.com/velonyapp/asset/internal/conf"
	"github.com/velonyapp/asset/internal/domain/vo"
)

var _ port.ImageUploadTokenManager = (*uploadTokenManager)(nil)

type uploadTokenManager struct {
	c *conf.Image
}

func NewUploadTokenManager(
	c *conf.Image,
) port.ImageUploadTokenManager {
	return &uploadTokenManager{
		c: c,
	}
}

func (m *uploadTokenManager) Generate(ctx context.Context, imageID vo.ImageID) (string, error) {
	path := "/v1/images/" + imageID.String() + ":upload"
	expires := strconv.FormatInt(time.Now().Add(m.c.UploadTokenTtl.AsDuration()).Unix(), 10)
	signature := hex.EncodeToString(m.signature("POST", path, expires))
	token := base64.RawURLEncoding.EncodeToString([]byte(expires + "." + signature))

	return "https://api.velony.app" + path + "?token=" + token, nil
}

func (m *uploadTokenManager) Verify(ctx context.Context, token string, imageID vo.ImageID) error {
	decoded, err := base64.RawURLEncoding.Strict().DecodeString(token)
	if err != nil || base64.RawURLEncoding.EncodeToString(decoded) != token {
		return port.ErrImageUploadTokenInvalid
	}

	expires, signature, ok := strings.Cut(string(decoded), ".")
	if !ok {
		return port.ErrImageUploadTokenInvalid
	}
	expiration, err := strconv.ParseInt(expires, 10, 64)
	if err != nil || expiration <= time.Now().Unix() {
		return port.ErrImageUploadTokenInvalid
	}

	suppliedSignature, err := hex.DecodeString(signature)
	if err != nil || len(suppliedSignature) != sha256.Size {
		return port.ErrImageUploadTokenInvalid
	}

	path := "/v1/images/" + imageID.String() + ":upload"
	if !hmac.Equal(suppliedSignature, m.signature("POST", path, expires)) {
		return port.ErrImageUploadTokenInvalid
	}

	return nil
}

func (m *uploadTokenManager) signature(method string, path string, expires string) []byte {
	payload := "asset-upload-v1\n" + method + "\n" + path + "\n" + expires

	mac := hmac.New(sha256.New, []byte(m.c.UploadTokenSecret))
	mac.Write([]byte(payload))
	return mac.Sum(nil)
}
