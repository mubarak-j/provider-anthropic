package clients

import (
	"reflect"
	"testing"
)

func TestTerraformConfiguration(t *testing.T) {
	cases := map[string]struct {
		creds   map[string]string
		want    map[string]any
		wantErr bool
	}{
		"Required": {
			creds: map[string]string{"api_key": "k", "organization_id": "unchecked"},
			want:  map[string]any{"api_key": "k", "organization_id": "unchecked"},
		},
		"WorkspaceAndUnknownKey": {
			creds: map[string]string{"api_key": "k", "organization_id": "o", "workspace_id": "w", "base_url": "x"},
			want:  map[string]any{"api_key": "k", "organization_id": "o", "workspace_id": "w"},
		},
		"MissingAPIKey":         {creds: map[string]string{"organization_id": "o"}, wantErr: true},
		"MissingOrganizationID": {creds: map[string]string{"api_key": "k"}, wantErr: true},
		"EmptyAPIKey":           {creds: map[string]string{"api_key": "", "organization_id": "o"}, wantErr: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := terraformConfiguration(tc.creds)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
			if !tc.wantErr && !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
