// Package registry is the only write path into the function registry: a bundle is admitted by
// internal/functions and then stored. Nothing is stored unless admission passes.
package registry

import (
	"context"
	"fmt"

	"github.com/naren-chakraview/dim/internal/functions"
	"github.com/naren-chakraview/dim/internal/pgstore"
	"github.com/naren-chakraview/dim/schemas"
)

// Install admits a signed bundle against trust and stores it. A refused bundle leaves no row.
func Install(ctx context.Context, st *pgstore.Store, bundle []byte, trust *functions.Trust) (*functions.Admitted, error) {
	a, err := functions.Admit(bundle, trust, schemas.CanonicalIDs())
	if err != nil {
		return nil, err
	}
	m := a.Manifest
	v := pgstore.FunctionVersion{
		Name: m.Name, Version: m.Version, Major: a.Version.Major, Minor: a.Version.Minor, Patch: a.Version.Patch,
		Scope: m.Scope, Description: m.Description, Input: m.Input, Output: m.Output,
		SideEffects: m.SideEffects, RiskClass: m.RiskClass,
		ManifestHash: a.ManifestHash, ModuleHash: a.ModuleHash,
		Manifest: a.ManifestCanon, Module: a.Module,
		Signer: a.SignerKeyID, Signature: a.Signature,
	}
	if err := st.PutFunction(ctx, v); err != nil {
		return nil, fmt.Errorf("store %s@%s: %w", m.Name, m.Version, err)
	}
	return a, nil
}
