package gona

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

const attachmentsPath = "/cloud-routing/routers/7/config/vrfs/8/attachments"

const attachmentListBody = `{"code":200,"data":[
{"attachmentId":3,"cloudRouter_id":7,"vrfId":8,"kind":"vlan","ipv4Cidr":"192.0.2.1/24","name":"a","mac":null,"attachMode":null,"interfaceId":null,"state":"requested","failureReason":null,"requestedOn":"2026-11-11T00:00:00.000Z","attachedOn":null,"failedOn":null,"detachRequestedOn":null,"detachedOn":null,"deletedOn":null,"stateUpdatedOn":"2026-11-11T00:00:00.000Z"},
{"attachmentId":4,"cloudRouter_id":7,"vrfId":8,"kind":"vlan","ipv4Cidr":"198.51.100.1/24","name":"b","mac":"aa:bb:cc:dd:ee:ff","attachMode":"live","interfaceId":12,"state":"attached","failureReason":null,"requestedOn":"2026-11-11T00:00:00.000Z","attachedOn":"2026-11-11T00:01:00.000Z","failedOn":null,"detachRequestedOn":null,"detachedOn":null,"deletedOn":null,"stateUpdatedOn":"2026-11-11T00:01:00.000Z"}
]}`

func TestListRouterVRFAttachmentsDecodesNullableFields(t *testing.T) {
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != attachmentsPath {
			t.Fatalf("request = %s %s, want GET %s", r.Method, r.URL.Path, attachmentsPath)
		}
		w.Write([]byte(attachmentListBody))
	})

	attachments, err := c.ListRouterVRFAttachments(7, 8)
	if err != nil {
		t.Fatal(err)
	}
	if len(attachments) != 2 {
		t.Fatalf("attachments = %+v, want 2", attachments)
	}
	a := attachments[0]
	if a.AttachmentID != 3 || a.RouterID != 7 || a.VrfID != 8 || a.Kind != "vlan" || a.Name != "a" || a.IPv4CIDR != "192.0.2.1/24" || a.State != "requested" {
		t.Errorf("first = %+v", a)
	}
	if a.MAC != nil || a.AttachMode != nil || a.InterfaceID != nil || a.FailureReason != nil {
		t.Errorf("first nullable fields = %v %v %v %v, want all nil", a.MAC, a.AttachMode, a.InterfaceID, a.FailureReason)
	}
	b := attachments[1]
	if b.MAC == nil || *b.MAC != "aa:bb:cc:dd:ee:ff" || b.AttachMode == nil || *b.AttachMode != "live" || b.InterfaceID == nil || *b.InterfaceID != 12 {
		t.Errorf("second = %+v", b)
	}

	str := func(p *string) interface{} {
		if p == nil {
			return nil
		}
		return *p
	}
	for _, tc := range []struct {
		name      string
		got, want interface{}
	}{
		{"first requestedOn", str(a.RequestedOn), "2026-11-11T00:00:00.000Z"},
		{"first attachedOn", str(a.AttachedOn), nil},
		{"first stateUpdatedOn", str(a.StateUpdatedOn), "2026-11-11T00:00:00.000Z"},
		{"second attachedOn", str(b.AttachedOn), "2026-11-11T00:01:00.000Z"},
		{"second stateUpdatedOn", str(b.StateUpdatedOn), "2026-11-11T00:01:00.000Z"},
		{"second failedOn", str(b.FailedOn), nil},
		{"second detachRequestedOn", str(b.DetachRequestedOn), nil},
		{"second detachedOn", str(b.DetachedOn), nil},
		{"second deletedOn", str(b.DeletedOn), nil},
	} {
		if tc.got != tc.want {
			t.Errorf("%s = %v, want %v", tc.name, tc.got, tc.want)
		}
	}
}

func TestGetRouterVRFAttachmentScansTheList(t *testing.T) {
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(attachmentListBody))
	})

	a, err := c.GetRouterVRFAttachment(7, 8, 4)
	if err != nil {
		t.Fatal(err)
	}
	if a.AttachmentID != 4 || a.State != "attached" {
		t.Fatalf("attachment = %+v, want 4 attached", a)
	}

	_, err = c.GetRouterVRFAttachment(7, 8, 99)
	if !IsV3NotFound(err) {
		t.Fatalf("missing id: err = %v, want V3NotFoundError", err)
	}
}

// A missing router or VRF is not-found.
func TestGetRouterVRFAttachmentPassesThroughNotFound(t *testing.T) {
	for name, tc := range map[string]struct {
		code int
		body string
	}{
		"router 404": {404, `{"code":404,"message":"The cloud router does not exist."}`},
		"vrf 400":    {400, `{"code":400,"message":"Your request is not valid.","errors":["This VRF does not exist."]}`},
	} {
		t.Run(name, func(t *testing.T) {
			c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.code)
				w.Write([]byte(tc.body))
			})
			if _, err := c.GetRouterVRFAttachment(7, 8, 3); !IsV3NotFound(err) {
				t.Fatalf("err = %v, want V3NotFoundError", err)
			}
		})
	}

	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
		w.Write([]byte(`{"code":500,"message":"An error occurred while processing your request."}`))
	})
	if _, err := c.GetRouterVRFAttachment(7, 8, 3); err == nil || IsV3NotFound(err) {
		t.Fatalf("500: err = %v, want a non-not-found error", err)
	}
}

func TestCreateRouterVRFAttachmentSendsAllFields(t *testing.T) {
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != attachmentsPath {
			t.Fatalf("request = %s %s, want POST %s", r.Method, r.URL.Path, attachmentsPath)
		}
		body, _ := io.ReadAll(r.Body)
		if want := `{"kind":"vlan","customerVlanId":42,"name":"lan","ipv4Cidr":"192.0.2.1/24"}`; string(body) != want {
			t.Fatalf("body = %s\nwant   %s", body, want)
		}
		w.Write([]byte(`{"code":200,"data":{"attachmentId":3}}`))
	})

	resp, err := c.CreateRouterVRFAttachment(7, 8, CreateRouterVRFAttachmentRequest{Kind: "vlan", CustomerVLANID: 42, Name: "lan", IPv4CIDR: "192.0.2.1/24"})
	if err != nil {
		t.Fatal(err)
	}
	if resp.AttachmentID != 3 {
		t.Fatalf("attachmentId = %d, want 3", resp.AttachmentID)
	}
}

func TestBindRouterVRFAttachmentPathAndErrors(t *testing.T) {
	var calls int
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Method != http.MethodPost || r.URL.Path != attachmentsPath+"/3/bind" {
			t.Fatalf("request = %s %s, want POST %s/3/bind", r.Method, r.URL.Path, attachmentsPath)
		}
		if calls == 1 {
			w.Write([]byte(`{"code":200,"data":{"interfaceId":12}}`))
			return
		}
		w.WriteHeader(400)
		w.Write([]byte(`{"code":400,"message":"Your request is not valid.","errors":["No hardware ID matches this on the Cloud Router. Contact support for assistance."],"error_details":{"bad_values":{"ethernetHardwareId":"No hardware ID matches this on the Cloud Router. Contact support for assistance."}}}`))
	})

	if err := c.BindRouterVRFAttachment(7, 8, 3); err != nil {
		t.Fatal(err)
	}
	err := c.BindRouterVRFAttachment(7, 8, 3)
	if err == nil || IsV3NotFound(err) || !strings.Contains(err.Error(), "No hardware ID matches") {
		t.Fatalf("err = %v, want a plain error naming the hardware id", err)
	}
}

func TestDeleteRouterVRFAttachmentPathAndNotFound(t *testing.T) {
	var calls int
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Method != http.MethodDelete || r.URL.Path != attachmentsPath+"/3" {
			t.Fatalf("request = %s %s, want DELETE %s/3", r.Method, r.URL.Path, attachmentsPath)
		}
		if calls == 1 {
			w.Write([]byte(`{"code":200,"data":null}`))
			return
		}
		w.WriteHeader(400)
		w.Write([]byte(`{"code":400,"message":"Your request is not valid.","errors":["This attachment does not exist."]}`))
	})

	if err := c.DeleteRouterVRFAttachment(7, 8, 3); err != nil {
		t.Fatal(err)
	}
	if err := c.DeleteRouterVRFAttachment(7, 8, 3); !IsV3NotFound(err) {
		t.Fatalf("err = %v, want V3NotFoundError", err)
	}
}
