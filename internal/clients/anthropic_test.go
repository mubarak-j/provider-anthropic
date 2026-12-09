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
			creds: map[string]string{keyAPIKey: "k", keyOrganizationID: "unchecked"},
			want:  map[string]any{keyAPIKey: "k", keyOrganizationID: "unchecked"},
		},
		"WorkspaceAndUnknownKey": {
			creds: map[string]string{keyAPIKey: "k", keyOrganizationID: "o", keyWorkspaceID: "w", "base_url": "x"},
			want:  map[string]any{keyAPIKey: "k", keyOrganizationID: "o", keyWorkspaceID: "w"},
		},
		"MissingAPIKey":         {creds: map[string]string{keyOrganizationID: "o"}, wantErr: true},
		"MissingOrganizationID": {creds: map[string]string{keyAPIKey: "k"}, wantErr: true},
		"EmptyAPIKey":           {creds: map[string]string{keyAPIKey: "", keyOrganizationID: "o"}, wantErr: true},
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
