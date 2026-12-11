// Copyright 2020 Google LLC. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path"
	"strings"
	"testing"
)

var openapiTests = []struct {
	name      string
	path      string
	protofile string
	buildTag  []string
}{
	{name: "Google Library example", path: "examples/google/example/library/v1/", protofile: "library.proto"},
	{name: "Body mapping", path: "examples/tests/bodymapping/", protofile: "message.proto"},
	{name: "Map fields", path: "examples/tests/mapfields/", protofile: "message.proto"},
	{name: "HTTP bindings", path: "examples/tests/httpbindings/", protofile: "message.proto"},
	{name: "Path params", path: "examples/tests/pathparams/", protofile: "message.proto"},
	{name: "Protobuf types", path: "examples/tests/protobuftypes/", protofile: "message.proto"},
	{name: "JSON options", path: "examples/tests/jsonoptions/", protofile: "message.proto"},
	{name: "Ignore services without annotations", path: "examples/tests/noannotations/", protofile: "message.proto"},
	{name: "Handle enums", path: "examples/tests/enums/", protofile: "message.proto"},
	{name: "Better summary", path: "examples/tests/summary/", protofile: "message.proto"},
	{name: "Message name pattern", path: "examples/tests/messagenamepattern/", protofile: "message.proto"},
	{name: "Validate", path: "examples/tests/validate/", protofile: "message.proto"},
	{name: "Field behaviors", path: "examples/tests/fieldbehaviors/", protofile: "message.proto"},
	{name: "Multiple default hosts", path: "examples/tests/multihost/", protofile: "message.proto"},
	{name: "Sibling query params", path: "examples/tests/siblingqueryparams/", protofile: "message.proto"},
	{name: "Schema name collisions", path: "examples/tests/schemacollision/", protofile: "message.proto"},
	{name: "Custom Params", path: "examples/tests/customparams/", protofile: "message.proto"},
	{name: "Custom Params with example", path: "examples/tests/customparamsexample/", protofile: "message.proto"},
	{name: "Custom responses", path: "examples/tests/customresponses/", protofile: "message.proto"},
	{name: "Custom default response", path: "examples/tests/customdefaultresponse/", protofile: "message.proto"},
	{name: "Custom Params with build tag set", path: "examples/tests/customparamsbuildtag/", protofile: "message.proto", buildTag: []string{"postman"}},
	{name: "Custom Params with build tag set for excluding method", path: "examples/tests/customparamsexclude/", protofile: "message.proto", buildTag: []string{"public_docs"}},
	{name: "Custom Params with build tag postman", path: "examples/tests/customparamspostmanonly/", protofile: "message.proto", buildTag: []string{"postman"}},
	{name: "Custom Params with build tag postman and public_docs", path: "examples/tests/customparamspostmanandpublic/", protofile: "message.proto", buildTag: []string{"postman", "public_docs"}},
	{name: "Internal docs method hidden from an untagged build", path: "examples/tests/internaldocs/", protofile: "message.proto"},
	{name: "Internal docs method shown to the internal_docs build", path: "examples/tests/internaldocsincluded/", protofile: "message.proto", buildTag: []string{"internal_docs"}},
	{name: "Additional bindings take their own summaries", path: "examples/tests/bindingsummaries/", protofile: "message.proto"},
	{name: "Service tag_name replaces the Go name as the tag", path: "examples/tests/tagname/", protofile: "message.proto"},
}

func TestOpenAPIProtobufNaming(t *testing.T) {
	for _, tt := range openapiTests {
		t.Run(tt.name, func(t *testing.T) {
			// Run protoc and the protoc-gen-openapi plugin to generate an OpenAPI spec.
			openAPICommand := "--openapi_out=version=0.0.1,naming=proto,validate=true"
			//loop over build tags and add them to the command
			if len(tt.buildTag) > 0 {
				for _, tag := range tt.buildTag {
					openAPICommand += ",build_tag=" + tag
				}
			}
			openAPICommand += ":."
			cmd := []string{
				"-I",
				"./",
				"-I",
				"examples",
				path.Join(tt.path, tt.protofile),
				openAPICommand,
			}
			fmt.Printf("Running protoc %s\n", strings.Join(cmd, " "))
			out, err := exec.Command("protoc", cmd...).CombinedOutput()
			if err != nil {
				fmt.Println(string(out))
				fmt.Printf("Command: protoc %s\n", strings.Join(cmd, " "))
				t.Fatalf("protoc failed: %+v", err)
			}
			// Verify that the generated spec matches our expected version.
			diffArgs := []string{"-u", "--color", path.Join(tt.path, "openapi.yaml"), "openapi.yaml"}
			output, err := exec.Command("diff", diffArgs...).CombinedOutput()
			if err != nil {
				fmt.Printf("Protoc output:\n%s\n", out)
				fmt.Printf("Command: protoc %s\n", strings.Join(cmd, " "))
				fmt.Printf("Command: diff %s\n", strings.Join(diffArgs, " "))
				fmt.Println(string(output))
				t.Fatalf("Diff failed: %+v", err)
			}
			// if the test succeeded, clean up
			os.Remove("openapi.yaml")
		})
	}
}

func TestOpenAPIJSONNaming(t *testing.T) {
	for _, tt := range openapiTests {
		t.Run(tt.name, func(t *testing.T) {
			// Run protoc and the protoc-gen-openapi plugin to generate an OpenAPI spec with JSON naming.
			openAPICommand := "--openapi_out=version=1.2.3,validate=true"
			//loop over build tags and add them to the command
			for _, tag := range tt.buildTag {
				openAPICommand += ",build_tag=" + tag
			}
			openAPICommand += ":."
			out, err := exec.Command("protoc",
				"-I", "./",
				"-I", "examples",
				path.Join(tt.path, tt.protofile),
				openAPICommand).CombinedOutput()
			if err != nil {
				fmt.Println(string(out))
				t.Fatalf("protoc failed: %+v", err)
			}

			// Verify that the generated spec matches our expected version.
			diffArgs := []string{"-u", "--color", path.Join(tt.path, "openapi_json.yaml"), "openapi.yaml"}
			output, err := exec.Command("diff", diffArgs...).CombinedOutput()
			if err != nil {
				fmt.Printf("Protoc output:\n%s\n", out)
				fmt.Println("Command: diff", strings.Join(diffArgs, " "))
				fmt.Println(string(output))
				t.Fatalf("Diff failed: %+v", err)
			}
			// if the test succeeded, clean up
			os.Remove("openapi.yaml")
		})
	}
}
