package user_service

import (
	"testing"

	"go.mau.fi/whatsmeow/appstate"
	"go.mau.fi/whatsmeow/types"
)

func TestBuildSaveContact(t *testing.T) {
	jid := types.NewJID("5511988887777", types.DefaultUserServer)
	lid := "123456@lid"

	patch := buildSaveContact(jid, &lid, "Ana", "Souza Lima")

	if patch.Type != appstate.WAPatchCriticalUnblockLow || len(patch.Mutations) != 1 {
		t.Fatalf("unexpected patch: %+v", patch)
	}
	m := patch.Mutations[0]
	if len(m.Index) != 2 || m.Index[0] != "contact" || m.Index[1] != "5511988887777@s.whatsapp.net" {
		t.Errorf("unexpected index: %v", m.Index)
	}
	action := m.Value.GetContactAction()
	if action.GetFullName() != "Ana Souza Lima" || action.GetFirstName() != "Ana" || action.GetLidJID() != lid {
		t.Errorf("unexpected action: %v", action)
	}
	if !action.GetSaveOnPrimaryAddressbook() {
		t.Error("contact must be saved on the primary address book")
	}
}

func TestBuildSaveContactWithoutLastNameOrLID(t *testing.T) {
	action := buildSaveContact(types.NewJID("5511988887777", types.DefaultUserServer), nil, "Ana", "").
		Mutations[0].Value.GetContactAction()

	if action.GetFullName() != "Ana" || action.LidJID != nil {
		t.Errorf("unexpected action: %v", action)
	}
}
