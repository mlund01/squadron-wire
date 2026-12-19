package workeridentity

import (
	"crypto/elliptic"
	"testing"
	"time"
)

func TestWorkerProofRoundTrip(t *testing.T) {
	key, err := GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := MarshalPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := ParsePrivateKey(encoded)
	if err != nil {
		t.Fatal(err)
	}
	jwk, err := PublicJWK(restored)
	if err != nil {
		t.Fatal(err)
	}
	public, err := ParsePublicJWK(jwk)
	if err != nil || public.Curve != elliptic.P256() {
		t.Fatalf("public JWK: %v", err)
	}
	thumbprint, err := Thumbprint(jwk)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	const tokenURL = "https://cc.example/internal/workers/token"
	assertion, err := SignClientAssertion(restored, "worker-1", tokenURL, now)
	if err != nil {
		t.Fatal(err)
	}
	assertionID, err := VerifyClientAssertion(assertion, "worker-1", tokenURL, public, now)
	if err != nil || assertionID == "" {
		t.Fatalf("assertion: id=%q err=%v", assertionID, err)
	}
	if _, err := VerifyClientAssertion(assertion, "worker-1", "https://other.example/internal/workers/token", public, now); err == nil {
		t.Fatal("accepted wrong assertion audience")
	}
	if _, err := VerifyClientAssertion(assertion, "worker-1", tokenURL, public, now.Add(2*time.Minute)); err == nil {
		t.Fatal("accepted expired assertion")
	}
	proof, err := SignDPoPProof(restored, "POST", tokenURL, "", now)
	if err != nil {
		t.Fatal(err)
	}
	proofID, err := VerifyDPoPProof(proof, "POST", tokenURL, "", thumbprint, now)
	if err != nil || proofID == "" {
		t.Fatalf("token proof: id=%q err=%v", proofID, err)
	}
	if _, err := VerifyDPoPProof(proof, "GET", tokenURL, "", thumbprint, now); err == nil {
		t.Fatal("accepted wrong HTTP method")
	}
	if _, err := VerifyDPoPProof(proof, "POST", tokenURL, "", "wrong-thumbprint", now); err == nil {
		t.Fatal("accepted wrong worker key")
	}
	if _, err := VerifyDPoPProof(proof, "POST", tokenURL, "", thumbprint, now.Add(2*time.Minute)); err == nil {
		t.Fatal("accepted expired proof")
	}
	accessProof, err := SignDPoPProof(restored, "GET", "https://cc.example/ws", "access-token", now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyDPoPProof(accessProof, "GET", "https://cc.example/ws", "access-token", thumbprint, now); err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyDPoPProof(accessProof, "GET", "https://cc.example/ws", "different-token", thumbprint, now); err == nil {
		t.Fatal("accepted wrong access token")
	}
}

func TestWorkerProofAllowsOnlyLoopbackHTTP(t *testing.T) {
	key, err := GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	for _, target := range []string{"http://localhost:8080/internal/worker/token", "http://127.0.0.1:8080/ws", "http://[::1]:8080/ws"} {
		if _, err := SignClientAssertion(key, "worker-1", target, now); err != nil {
			t.Fatalf("local assertion %s: %v", target, err)
		}
		if _, err := SignDPoPProof(key, "GET", target, "", now); err != nil {
			t.Fatalf("local proof %s: %v", target, err)
		}
	}
	for _, target := range []string{"http://remote.example/ws", "http://localhost.evil/ws", "ws://localhost/ws"} {
		if _, err := SignClientAssertion(key, "worker-1", target, now); err == nil {
			t.Fatalf("accepted assertion target %s", target)
		}
		if _, err := SignDPoPProof(key, "GET", target, "", now); err == nil {
			t.Fatalf("accepted proof target %s", target)
		}
	}
}
