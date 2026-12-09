package config

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

const credID = "vcrd_2"

func TestMissingID(t *testing.T) {
	notFound := missingID(vaultIDParam)
	diag := func(sev tfprotov6.DiagnosticSeverity, detail string) []*tfprotov6.Diagnostic {
		return []*tfprotov6.Diagnostic{{Severity: sev, Summary: "Request to the Anthropic API failed", Detail: detail}}
	}
	cases := map[string]struct {
		diags []*tfprotov6.Diagnostic
		want  bool
	}{
		"MissingID":      {diags: diag(tfprotov6.DiagnosticSeverityError, "missing required vault_id parameter"), want: true},
		"OtherParameter": {diags: diag(tfprotov6.DiagnosticSeverityError, "missing required agent_id parameter")},
		"OtherError":     {diags: diag(tfprotov6.DiagnosticSeverityError, "401 Unauthorized")},
		"Warning":        {diags: diag(tfprotov6.DiagnosticSeverityWarning, "missing required vault_id parameter")},
		"None":           {},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := notFound(tc.diags); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestVaultCredentialExternalName(t *testing.T) {
	e := vaultCredentialExternalName()

	idCases := map[string]struct {
		externalName string
		want         string
		wantErr      bool
	}{
		"Full":     {externalName: "vlt_1/vcrd_2", want: credID},
		"NotYet":   {externalName: ""},
		"NoVault":  {externalName: credID, wantErr: true},
		"NoCredID": {externalName: "vlt_1/", wantErr: true},
	}
	// An import annotation whose vault differs from the spec must fail, or the
	// read misses and the provider creates a second credential.
	if _, err := e.GetIDFn(context.Background(), "vlt_A/vcrd_2", map[string]any{vaultIDParam: "vlt_B"}, nil); err == nil || !strings.Contains(err.Error(), "vlt_B") {
		t.Fatalf("vault mismatch: got %v, want an error that names vlt_B", err)
	}
	if got, err := e.GetIDFn(context.Background(), "vlt_A/vcrd_2", map[string]any{vaultIDParam: "vlt_A"}, nil); err != nil || got != credID {
		t.Fatalf("matching vault: got %q, %v", got, err)
	}
	for name, tc := range idCases {
		t.Run("GetIDFn/"+name, func(t *testing.T) {
			got, err := e.GetIDFn(context.Background(), tc.externalName, nil, nil)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
			if err != nil && !strings.Contains(err.Error(), "<vault_id>/<credential_id>") {
				t.Fatalf("error %q does not name the format", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}

	nameCases := map[string]struct {
		state   map[string]any
		want    string
		wantErr bool
	}{
		"Full":    {state: map[string]any{vaultIDParam: "vlt_1", "id": credID}, want: "vlt_1/vcrd_2"},
		"NoID":    {state: map[string]any{vaultIDParam: "vlt_1"}, wantErr: true},
		"NoVault": {state: map[string]any{"id": credID}, wantErr: true},
	}
	for name, tc := range nameCases {
		t.Run("GetExternalNameFn/"+name, func(t *testing.T) {
			got, err := e.GetExternalNameFn(tc.state)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}

	argCases := map[string]struct {
		params       map[string]any
		externalName string
		want         any
	}{
		"FromExternalName": {params: map[string]any{}, externalName: "vlt_1/vcrd_2", want: "vlt_1"},
		"SpecWins":         {params: map[string]any{vaultIDParam: "vlt_9"}, externalName: "vlt_1/vcrd_2", want: "vlt_9"},
		"NotYet":           {params: map[string]any{}, externalName: ""},
	}
	for name, tc := range argCases {
		t.Run("SetIdentifierArgumentFn/"+name, func(t *testing.T) {
			e.SetIdentifierArgumentFn(tc.params, tc.externalName)
			if got := tc.params[vaultIDParam]; got != tc.want {
				t.Fatalf("vault_id = %v, want %v", got, tc.want)
			}
		})
	}

	missing := []*tfprotov6.Diagnostic{{Severity: tfprotov6.DiagnosticSeverityError, Detail: "missing required credential_id parameter"}}
	if !e.IsNotFoundDiagnosticFn(missing) {
		t.Fatal("missing credential_id must count as not found")
	}
}
