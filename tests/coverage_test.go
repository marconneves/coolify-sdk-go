package coolify_sdk_test

import (
	"bufio"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	sdk "github.com/marconneves/coolify-sdk-go"
)

// TestEveryOperationHasAMethod checks that each operation of the pinned
// Coolify OpenAPI document is mapped in routes.txt and that the mapped
// method exists on the corresponding Sdk group.
func TestEveryOperationHasAMethod(t *testing.T) {
	raw, err := os.ReadFile("../internal/codegen/openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(raw, &spec); err != nil {
		t.Fatal(err)
	}

	f, err := os.Open("../internal/codegen/routes.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	routes := map[string][2]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		routes[fields[0]] = [2]string{fields[2], fields[3]}
	}

	// receiver type name -> value holding the methods
	s := sdk.Init("http://localhost", "token")
	receivers := map[string]reflect.Value{"Sdk": reflect.ValueOf(s)}
	sv := reflect.ValueOf(s).Elem()
	for i := 0; i < sv.NumField(); i++ {
		f := sv.Field(i)
		if f.Kind() == reflect.Ptr && !f.IsNil() && f.Type().Elem().Kind() == reflect.Struct {
			receivers[f.Type().Elem().Name()] = f
		}
	}

	count := 0
	for path, ops := range spec.Paths {
		for verb, rawOp := range ops {
			switch verb {
			case "get", "post", "put", "patch", "delete":
			default:
				continue
			}
			var op struct {
				OperationID string `json:"operationId"`
			}
			if err := json.Unmarshal(rawOp, &op); err != nil {
				t.Fatal(err)
			}
			count++
			r, ok := routes[op.OperationID]
			if !ok {
				t.Errorf("%s %s (%s) is not mapped in routes.txt", strings.ToUpper(verb), path, op.OperationID)
				continue
			}
			recv, ok := receivers[r[0]]
			if !ok {
				t.Errorf("%s: receiver %s is not exposed by sdk.Init", op.OperationID, r[0])
				continue
			}
			if !recv.MethodByName(r[1]).IsValid() {
				t.Errorf("%s: %s has no method %s", op.OperationID, r[0], r[1])
			}
		}
	}
	if count != len(routes) {
		t.Errorf("spec has %d operations, routes.txt maps %d", count, len(routes))
	}
	t.Logf("%d operations covered", count)
}
