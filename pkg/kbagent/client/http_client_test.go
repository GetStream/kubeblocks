/*
Copyright (C) 2022-2025 ApeCloud Co., Ltd

This file is part of KubeBlocks project

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as published by
the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program.  If not, see <http://www.gnu.org/licenses/>.
*/

package client

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/apecloud/kubeblocks/pkg/kbagent/proto"
)

// Why: modules targeting go >= 1.26 reject an unbracketed IPv6 host in a URL (urlstrictcolons).
func TestActionReachesIPv6Pod(t *testing.T) {
	ln, err := net.Listen("tcp6", "[::1]:0")
	if err != nil {
		t.Skip("no IPv6 loopback on this host")
	}
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"output":"b2s="}`))
	}))
	srv.Listener = ln
	srv.Start()
	defer srv.Close()

	c := &httpClient{host: "::1", port: int32(ln.Addr().(*net.TCPAddr).Port), client: srv.Client()}
	rsp, err := c.Action(context.Background(), proto.ActionRequest{Action: "roleProbe"})
	if err != nil {
		t.Fatalf("action on an IPv6 pod failed: %v", err)
	}
	if string(rsp.Output) != "ok" {
		t.Fatalf("unexpected output %q", rsp.Output)
	}
}
