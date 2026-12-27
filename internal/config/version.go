package config

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

// RouteVersion represents the computed version hash of a resolved route.
// It provides deterministic versioning for route configuration changes,
// enabling lineage tracking to detect when route definitions change.
type RouteVersion struct {
	// Hash is the SHA256 hash of the canonical route serialization (64-char hex string)
	Hash string

	// Canonical is the canonical JSON representation (for debugging, optional)
	Canonical string
}

// String returns the hex hash string
func (rv *RouteVersion) String() string {
	return rv.Hash
}

// versionFormat is part of every hash, so a version from another format never equals one from this format.
// Without it, a route stored by an older dim, whose hash left settings out, could look unchanged by a write
// that takes such a setting away. Change it when the hash comes to cover the same route differently.
const versionFormat = 2

// ComputeRouteVersion computes a deterministic version hash for a resolved route.
//
// The hash covers the JSON that the database keeps for the route, so whatever is stored is covered, and a
// setting added to RouteSpec is too. Keys are sorted, so the order of the fields does not matter. Left out
// are RouteVersion, which is the result, and each contract's ContractVersion, which dim works out when it
// loads the contract. See docs/decisions/0009-route-version-covers-every-setting.md.
func ComputeRouteVersion(route *RouteSpec) (*RouteVersion, error) {
	if route == nil {
		return nil, fmt.Errorf("route is nil")
	}
	hashed := *route
	hashed.Contracts = append([]ContractSpec(nil), route.Contracts...)
	for i := range hashed.Contracts {
		hashed.Contracts[i].ContractVersion = ""
	}
	raw, err := json.Marshal(hashed)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal route to JSON: %w", err)
	}
	// Read it back as maps, which marshal with their keys sorted. Numbers stay as they were written.
	var sorted interface{}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&sorted); err != nil {
		return nil, fmt.Errorf("failed to read route JSON: %w", err)
	}
	canonical, err := json.MarshalIndent(map[string]interface{}{"format": versionFormat, "route": sorted}, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal route to JSON: %w", err)
	}
	hash := sha256.Sum256(canonical)
	return &RouteVersion{Hash: hex.EncodeToString(hash[:]), Canonical: string(canonical)}, nil
}

// VerifyRouteVersionDeterminism verifies that calling ComputeRouteVersion multiple times
// on the same route produces identical hashes. This is a testing helper.
func VerifyRouteVersionDeterminism(route *RouteSpec, iterations int) (bool, string, error) {
	if iterations < 2 {
		iterations = 2
	}

	var firstHash string
	for i := 0; i < iterations; i++ {
		rv, err := ComputeRouteVersion(route)
		if err != nil {
			return false, "", fmt.Errorf("iteration %d failed: %w", i, err)
		}

		if i == 0 {
			firstHash = rv.Hash
		} else if rv.Hash != firstHash {
			return false, firstHash, fmt.Errorf("hash mismatch at iteration %d: expected %s, got %s", i, firstHash, rv.Hash)
		}
	}

	return true, firstHash, nil
}
