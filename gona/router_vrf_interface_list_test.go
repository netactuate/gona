package gona

import (
	"net/http"
	"testing"
)

func TestListRouterVRFInterfacesDecodesListAndObject(t *testing.T) {
	for name, body := range map[string]string{
		"list":   `{"code":200,"data":[{"interfaceId":12,"type":"dummy","name":"lan1"},{"interfaceId":13,"type":"wireguard","name":"wg"}]}`,
		"object": `{"code":200,"data":{"12":{"interfaceId":12,"type":"dummy","name":"lan1"},"13":{"interfaceId":13,"type":"wireguard","name":"wg"}}}`,
	} {
		t.Run(name, func(t *testing.T) {
			c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(body)) })
			got, err := c.ListRouterVRFInterfaces(7, 8)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != 2 || got["12"].Name != "lan1" || got["13"].Type != "wireguard" {
				t.Fatalf("got %+v", got)
			}
		})
	}
}
