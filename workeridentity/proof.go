// Package workeridentity implements the key and proof formats used by the
// Squadron worker connection. Authorization remains a Command Center concern.
package workeridentity

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

const AssertionLifetime = time.Minute
const ProofLifetime = time.Minute

type dpopClaims struct {
	jwt.Claims
	Method string `json:"htm"`
	URI    string `json:"htu"`
	Hash   string `json:"ath,omitempty"`
}

// GenerateKey creates the worker's locally held signing key.
func GenerateKey() (*ecdsa.PrivateKey, error) {
	return ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
}

func MarshalPrivateKey(key *ecdsa.PrivateKey) ([]byte, error) {
	if !validPrivateKey(key) {
		return nil, errors.New("worker key must use P-256")
	}
	return x509.MarshalPKCS8PrivateKey(key)
}

func ParsePrivateKey(data []byte) (*ecdsa.PrivateKey, error) {
	parsed, err := x509.ParsePKCS8PrivateKey(data)
	if err != nil {
		return nil, fmt.Errorf("parse worker key: %w", err)
	}
	key, ok := parsed.(*ecdsa.PrivateKey)
	if !ok || !validPrivateKey(key) {
		return nil, errors.New("worker key must use P-256")
	}
	return key, nil
}

func validPrivateKey(key *ecdsa.PrivateKey) bool {
	return key != nil && key.Curve == elliptic.P256() && key.D != nil &&
		key.PublicKey.X != nil && key.PublicKey.Y != nil
}

// PublicJWK returns only the public part of a worker key.
func PublicJWK(key *ecdsa.PrivateKey) (jose.JSONWebKey, error) {
	if !validPrivateKey(key) {
		return jose.JSONWebKey{}, errors.New("worker key must use P-256")
	}
	return jose.JSONWebKey{Key: &key.PublicKey}, nil
}

func ParsePublicJWK(jwk jose.JSONWebKey) (*ecdsa.PublicKey, error) {
	key, ok := jwk.Key.(*ecdsa.PublicKey)
	if !ok || !jwk.IsPublic() || !jwk.Valid() || key.Curve != elliptic.P256() {
		return nil, errors.New("worker public key must be a valid P-256 JWK")
	}
	return key, nil
}

// Thumbprint is the RFC 7638 SHA-256 JWK thumbprint encoded as base64url.
func Thumbprint(jwk jose.JSONWebKey) (string, error) {
	if _, err := ParsePublicJWK(jwk); err != nil {
		return "", err
	}
	digest, err := jwk.Thumbprint(crypto.SHA256)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(digest), nil
}

func randomID() (string, error) {
	value := make([]byte, 16)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(value), nil
}

// SignClientAssertion produces an RFC 7523 private-key JWT for the worker
// token endpoint. The caller must never reuse the returned assertion.
func SignClientAssertion(key *ecdsa.PrivateKey, workerID, tokenURL string, now time.Time) (string, error) {
	if !validPrivateKey(key) || workerID == "" || !validWorkerTarget(tokenURL) {
		return "", errors.New("invalid worker assertion parameters")
	}
	id, err := randomID()
	if err != nil {
		return "", err
	}
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.ES256, Key: key},
		(&jose.SignerOptions{}).WithType("JWT"))
	if err != nil {
		return "", err
	}
	return jwt.Signed(signer).Claims(jwt.Claims{
		Issuer: workerID, Subject: workerID, Audience: jwt.Audience{tokenURL},
		ID: id, IssuedAt: jwt.NewNumericDate(now), Expiry: jwt.NewNumericDate(now.Add(AssertionLifetime)),
	}).Serialize()
}

// VerifyClientAssertion checks the signed assertion and returns its replay ID.
// The caller must atomically reserve that ID until its expiry.
func VerifyClientAssertion(raw, workerID, tokenURL string, publicKey *ecdsa.PublicKey, now time.Time) (string, error) {
	if publicKey == nil || publicKey.Curve != elliptic.P256() {
		return "", errors.New("invalid registered worker key")
	}
	token, err := jwt.ParseSigned(raw, []jose.SignatureAlgorithm{jose.ES256})
	if err != nil || len(token.Headers) != 1 {
		return "", errors.New("invalid worker assertion")
	}
	var claims jwt.Claims
	if err := token.Claims(publicKey, &claims); err != nil {
		return "", errors.New("invalid worker assertion signature")
	}
	if claims.Issuer != workerID || claims.Subject != workerID ||
		len(claims.Audience) != 1 || claims.Audience[0] != tokenURL ||
		claims.ID == "" || claims.IssuedAt == nil || claims.Expiry == nil ||
		claims.IssuedAt.Time().After(now.Add(30*time.Second)) ||
		claims.Expiry.Time().After(claims.IssuedAt.Time().Add(AssertionLifetime)) ||
		claims.Expiry.Time().Before(now) {
		return "", errors.New("invalid worker assertion claims")
	}
	return claims.ID, nil
}

// SignDPoPProof signs one RFC 9449 HTTP request. accessToken is empty at the
// token endpoint; protected resources include its SHA-256 hash in ath.
func SignDPoPProof(key *ecdsa.PrivateKey, method, uri, accessToken string, now time.Time) (string, error) {
	jwk, err := PublicJWK(key)
	if err != nil {
		return "", err
	}
	if method == "" || !validWorkerTarget(uri) {
		return "", errors.New("invalid DPoP target")
	}
	id, err := randomID()
	if err != nil {
		return "", err
	}
	claims := dpopClaims{
		Claims: jwt.Claims{ID: id, IssuedAt: jwt.NewNumericDate(now)},
		Method: method, URI: uri,
	}
	if accessToken != "" {
		sum := sha256.Sum256([]byte(accessToken))
		claims.Hash = base64.RawURLEncoding.EncodeToString(sum[:])
	}
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.ES256, Key: key},
		(&jose.SignerOptions{}).WithType("dpop+jwt").WithHeader("jwk", jwk))
	if err != nil {
		return "", err
	}
	return jwt.Signed(signer).Claims(claims).Serialize()
}

// HTTP targets are accepted only for the explicitly selected loopback worker
// transport. Callers still decide whether to enable that transport.
func validWorkerTarget(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil || u.Fragment != "" {
		return false
	}
	if u.Scheme == "https" {
		return true
	}
	if u.Scheme != "http" {
		return false
	}
	host := u.Hostname()
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}

// VerifyDPoPProof verifies method, target, access-token binding and worker-key
// binding. The returned jti must be reserved in a shared replay store.
func VerifyDPoPProof(raw, method, uri, accessToken, expectedThumbprint string, now time.Time) (string, error) {
	token, err := jwt.ParseSigned(raw, []jose.SignatureAlgorithm{jose.ES256})
	if err != nil || len(token.Headers) != 1 {
		return "", errors.New("invalid DPoP proof")
	}
	header := token.Headers[0]
	if header.JSONWebKey == nil || header.ExtraHeaders[jose.HeaderType] != "dpop+jwt" {
		return "", errors.New("invalid DPoP header")
	}
	key, err := ParsePublicJWK(*header.JSONWebKey)
	if err != nil {
		return "", err
	}
	thumbprint, err := Thumbprint(*header.JSONWebKey)
	if err != nil || thumbprint != expectedThumbprint {
		return "", errors.New("DPoP key mismatch")
	}
	var claims dpopClaims
	if err := token.Claims(key, &claims); err != nil {
		return "", errors.New("invalid DPoP signature")
	}
	if claims.ID == "" || claims.IssuedAt == nil ||
		claims.IssuedAt.Time().After(now.Add(30*time.Second)) ||
		claims.IssuedAt.Time().Before(now.Add(-ProofLifetime)) ||
		claims.Method != method || claims.URI != uri {
		return "", errors.New("invalid DPoP claims")
	}
	if accessToken == "" {
		if claims.Hash != "" {
			return "", errors.New("unexpected DPoP access-token hash")
		}
	} else {
		sum := sha256.Sum256([]byte(accessToken))
		if claims.Hash != base64.RawURLEncoding.EncodeToString(sum[:]) {
			return "", errors.New("DPoP access-token hash mismatch")
		}
	}
	return claims.ID, nil
}
