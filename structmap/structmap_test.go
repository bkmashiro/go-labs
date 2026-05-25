package structmap

import (
	"strings"
	"testing"
)

// ---- helpers ----

func mustToMap(t *testing.T, v any, opts ...Option) map[string]any {
	t.Helper()
	m, err := ToMap(v, opts...)
	if err != nil {
		t.Fatalf("ToMap failed: %v", err)
	}
	return m
}

// ---- structs used in tests ----

type Address struct {
	Street string `map:"street"`
	City   string `map:"city"`
}

type User struct {
	Name   string  `map:"name"`
	Age    int     `map:"age"`
	Secret string  `map:"-"`
	Email  string  `map:"email,omitempty"`
	Addr   Address // no tag: uses field name "Addr"
}

type EmbedBase struct {
	ID   int    `map:"id"`
	Kind string `map:"kind"`
}

type WithEmbed struct {
	EmbedBase
	Extra string `map:"extra"`
}

type WithPointer struct {
	Name    string   `map:"name"`
	Address *Address `map:"address"`
}

type WithSlice struct {
	Tags []string `map:"tags"`
}

type unexported struct {
	Public  string `map:"public"`
	private string //nolint:unused
}

// Struct using json tags for TestToMap_CustomTag
type JSONTagged struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

// ---- ToMap tests ----

func TestToMap_Basic(t *testing.T) {
	u := User{Name: "Alice", Age: 30, Secret: "s3cr3t"}
	m := mustToMap(t, u)

	if m["name"] != "Alice" {
		t.Errorf("expected name=Alice, got %v", m["name"])
	}
	if m["age"] != int64(30) {
		t.Errorf("expected age=30, got %v (%T)", m["age"], m["age"])
	}
	// Addr should be present as nested map
	if _, ok := m["Addr"]; !ok {
		t.Error("expected Addr key")
	}
}

func TestToMap_TagName(t *testing.T) {
	u := User{Name: "Bob", Age: 25}
	m := mustToMap(t, u)
	if _, ok := m["name"]; !ok {
		t.Error("expected key 'name' from tag")
	}
	if _, ok := m["Name"]; ok {
		t.Error("should not have key 'Name' (untagged field name)")
	}
}

func TestToMap_SkipDash(t *testing.T) {
	u := User{Name: "Carol", Secret: "topsecret"}
	m := mustToMap(t, u)
	if _, ok := m["Secret"]; ok {
		t.Error("'-' tagged field should be skipped")
	}
	if _, ok := m["-"]; ok {
		t.Error("'-' tagged field should not appear as '-'")
	}
}

func TestToMap_OmitEmpty(t *testing.T) {
	u := User{Name: "Dave"} // Age=0, Email="", Addr=zero
	m := mustToMap(t, u, WithOmitEmpty())
	if _, ok := m["age"]; ok {
		t.Error("OmitEmpty: age=0 should be absent")
	}
	if _, ok := m["email"]; ok {
		t.Error("OmitEmpty: empty email should be absent")
	}
	if m["name"] != "Dave" {
		t.Errorf("non-zero name should be present, got %v", m["name"])
	}
}

func TestToMap_NestedStruct(t *testing.T) {
	u := User{
		Name: "Eve",
		Addr: Address{Street: "Main St", City: "Springfield"},
	}
	m := mustToMap(t, u)
	addrMap, ok := m["Addr"].(map[string]any)
	if !ok {
		t.Fatalf("Addr should be map[string]any, got %T", m["Addr"])
	}
	if addrMap["street"] != "Main St" {
		t.Errorf("expected street=Main St, got %v", addrMap["street"])
	}
	if addrMap["city"] != "Springfield" {
		t.Errorf("expected city=Springfield, got %v", addrMap["city"])
	}
}

func TestToMap_Pointer(t *testing.T) {
	addr := &Address{Street: "Elm St", City: "Shelbyville"}
	wp := WithPointer{Name: "Frank", Address: addr}
	m := mustToMap(t, wp)
	addrMap, ok := m["address"].(map[string]any)
	if !ok {
		t.Fatalf("address should be map[string]any, got %T", m["address"])
	}
	if addrMap["street"] != "Elm St" {
		t.Errorf("expected street=Elm St, got %v", addrMap["street"])
	}
}

func TestToMap_NilPointer(t *testing.T) {
	wp := WithPointer{Name: "Grace", Address: nil}
	m := mustToMap(t, wp)
	if val, ok := m["address"]; ok && val != nil {
		t.Errorf("nil pointer field should be nil or absent, got %v", val)
	}
}

func TestToMap_Slice(t *testing.T) {
	ws := WithSlice{Tags: []string{"go", "reflect"}}
	m := mustToMap(t, ws)
	tags, ok := m["tags"].([]any)
	if !ok {
		t.Fatalf("tags should be []any, got %T", m["tags"])
	}
	if len(tags) != 2 {
		t.Errorf("expected 2 tags, got %d", len(tags))
	}
	if tags[0] != "go" {
		t.Errorf("expected first tag=go, got %v", tags[0])
	}
}

func TestToMap_UnexportedSkipped(t *testing.T) {
	u := unexported{Public: "visible", private: "hidden"}
	m := mustToMap(t, u)
	if _, ok := m["private"]; ok {
		t.Error("unexported field should be skipped")
	}
	if m["public"] != "visible" {
		t.Errorf("expected public=visible, got %v", m["public"])
	}
}

func TestToMap_FlattenEmbedded(t *testing.T) {
	we := WithEmbed{
		EmbedBase: EmbedBase{ID: 1, Kind: "user"},
		Extra:     "bonus",
	}
	m := mustToMap(t, we, WithFlattenEmbedded())
	if m["id"] != int64(1) {
		t.Errorf("expected id=1, got %v", m["id"])
	}
	if m["kind"] != "user" {
		t.Errorf("expected kind=user, got %v", m["kind"])
	}
	if m["extra"] != "bonus" {
		t.Errorf("expected extra=bonus, got %v", m["extra"])
	}
	// EmbedBase should not appear as a nested key
	if _, ok := m["EmbedBase"]; ok {
		t.Error("EmbedBase should not appear as a key when flattening")
	}
}

func TestToMap_TransformKey(t *testing.T) {
	type Simple struct {
		FirstName string `map:"FirstName"`
		LastName  string `map:"LastName"`
	}
	s := Simple{FirstName: "John", LastName: "Doe"}
	m := mustToMap(t, s, WithTransformKey(strings.ToLower))
	if _, ok := m["firstname"]; !ok {
		t.Error("expected lowercase key 'firstname'")
	}
	if _, ok := m["lastname"]; !ok {
		t.Error("expected lowercase key 'lastname'")
	}
}

// ---- FromMap tests ----

func TestFromMap_Basic(t *testing.T) {
	m := map[string]any{
		"name": "Heidi",
		"age":  int64(22),
	}
	var u User
	if err := FromMap(m, &u); err != nil {
		t.Fatalf("FromMap failed: %v", err)
	}
	if u.Name != "Heidi" {
		t.Errorf("expected Name=Heidi, got %v", u.Name)
	}
	if u.Age != 22 {
		t.Errorf("expected Age=22, got %v", u.Age)
	}
}

func TestFromMap_TagName(t *testing.T) {
	m := map[string]any{"name": "Ivan"}
	var u User
	if err := FromMap(m, &u); err != nil {
		t.Fatalf("FromMap failed: %v", err)
	}
	if u.Name != "Ivan" {
		t.Errorf("expected Name=Ivan via tag, got %v", u.Name)
	}
}

func TestFromMap_MissingKey(t *testing.T) {
	m := map[string]any{"name": "Judy"}
	var u User
	if err := FromMap(m, &u); err != nil {
		t.Fatalf("FromMap failed: %v", err)
	}
	if u.Age != 0 {
		t.Errorf("missing key should leave Age at zero, got %v", u.Age)
	}
}

func TestFromMap_TypeCoercion(t *testing.T) {
	// float64 → int (common from JSON-like maps)
	m := map[string]any{"age": float64(28)}
	var u User
	if err := FromMap(m, &u); err != nil {
		t.Fatalf("FromMap failed: %v", err)
	}
	if u.Age != 28 {
		t.Errorf("expected Age=28 after float64→int coercion, got %v", u.Age)
	}
}

func TestFromMap_StringToInt(t *testing.T) {
	m := map[string]any{"age": "42"}
	var u User
	if err := FromMap(m, &u); err != nil {
		t.Fatalf("FromMap failed: %v", err)
	}
	if u.Age != 42 {
		t.Errorf("expected Age=42 after string→int coercion, got %v", u.Age)
	}
}

func TestFromMap_NestedMap(t *testing.T) {
	m := map[string]any{
		"name": "Karl",
		"Addr": map[string]any{
			"street": "Oak Ave",
			"city":   "Gotham",
		},
	}
	var u User
	if err := FromMap(m, &u); err != nil {
		t.Fatalf("FromMap failed: %v", err)
	}
	if u.Addr.Street != "Oak Ave" {
		t.Errorf("expected Street=Oak Ave, got %v", u.Addr.Street)
	}
	if u.Addr.City != "Gotham" {
		t.Errorf("expected City=Gotham, got %v", u.Addr.City)
	}
}

func TestFromMap_NonPointer_Error(t *testing.T) {
	var u User
	err := FromMap(map[string]any{}, u)
	if err == nil {
		t.Error("expected error for non-pointer dest")
	}
}

func TestFromMap_NonStruct_Error(t *testing.T) {
	n := 42
	err := FromMap(map[string]any{}, &n)
	if err == nil {
		t.Error("expected error for non-struct dest")
	}
}

func TestRoundTrip(t *testing.T) {
	original := User{
		Name:  "Lena",
		Age:   35,
		Email: "lena@example.com",
		Addr:  Address{Street: "Pine Rd", City: "Metropolis"},
	}
	m, err := ToMap(original)
	if err != nil {
		t.Fatalf("ToMap failed: %v", err)
	}

	var restored User
	if err := FromMap(m, &restored); err != nil {
		t.Fatalf("FromMap failed: %v", err)
	}

	if restored.Name != original.Name {
		t.Errorf("Name: want %q, got %q", original.Name, restored.Name)
	}
	if restored.Age != original.Age {
		t.Errorf("Age: want %d, got %d", original.Age, restored.Age)
	}
	if restored.Email != original.Email {
		t.Errorf("Email: want %q, got %q", original.Email, restored.Email)
	}
	if restored.Addr.Street != original.Addr.Street {
		t.Errorf("Addr.Street: want %q, got %q", original.Addr.Street, restored.Addr.Street)
	}
	if restored.Addr.City != original.Addr.City {
		t.Errorf("Addr.City: want %q, got %q", original.Addr.City, restored.Addr.City)
	}
}

func TestToMap_OmitEmptyTag(t *testing.T) {
	// email has omitempty in tag; age does not
	// Without WithOmitEmpty(), only email=zero should be omitted
	u := User{Name: "Mia", Age: 0, Email: ""}
	m := mustToMap(t, u)
	// age has no omitempty in tag, so it appears even at zero
	if _, ok := m["age"]; !ok {
		t.Error("age should appear (no omitempty tag) even at zero")
	}
	// email has omitempty in tag, should be absent when zero
	if _, ok := m["email"]; ok {
		t.Error("email with omitempty tag should be absent when zero")
	}
}

func TestToMap_CustomTag(t *testing.T) {
	jt := JSONTagged{Name: "Nora", Age: 27}
	m := mustToMap(t, jt, WithTag("json"))
	if m["name"] != "Nora" {
		t.Errorf("expected name=Nora via json tag, got %v", m["name"])
	}
	if m["age"] != int64(27) {
		t.Errorf("expected age=27 via json tag, got %v", m["age"])
	}
}
