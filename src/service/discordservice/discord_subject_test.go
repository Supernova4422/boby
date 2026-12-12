package discordservice

import (
	"testing"

	"github.com/BKrajancic/boby/m/v2/src/service"
	"github.com/BKrajancic/boby/m/v2/src/storage"
	"github.com/bwmarrin/discordgo"
)

func TestParserDiscordMentionSafety(t *testing.T) {
	parser := parserDiscord()

	valid := map[string]string{
		"<@!123456>": "123456",
		"<@123456>":  "123456",
		"<@&987654>": "987654",
	}
	for input, want := range valid {
		got, err := parser["user"](input)
		if err != nil {
			t.Fatalf("unexpected error for %q: %v", input, err)
		}
		if got != want {
			t.Fatalf("parser[%q] = %q, want %q", input, got, want)
		}
	}

	for _, bad := range []string{"", "a", "<@>", "<@!>", "notamention"} {
		if _, err := parser["user"](bad); err == nil {
			t.Fatalf("expected error for malformed mention %q, got nil", bad)
		}
	}
}

func TestInteractionHelpersNoPanicOnDMAndNonStringOptions(t *testing.T) {
	dm := &discordgo.InteractionCreate{
		Interaction: &discordgo.Interaction{
			User: &discordgo.User{ID: "42", Username: "dmuser"},
		},
	}
	if got := interactionUsername(dm); got != "dmuser" {
		t.Fatalf("expected dmuser, got %q", got)
	}
	if got := interactionUsername(&discordgo.InteractionCreate{Interaction: &discordgo.Interaction{}}); got != "unknown" {
		t.Fatalf("expected unknown, got %q", got)
	}

	intOpt := &discordgo.ApplicationCommandInteractionDataOption{
		Type:  discordgo.ApplicationCommandOptionInteger,
		Value: float64(42),
	}
	if got := formatOptionValue(intOpt); got != "42" {
		t.Fatalf("expected '42', got %q", got)
	}
}

func TestOnSlashCommandIgnoresNonCommandInteractions(t *testing.T) {
	d := &DiscordSubject{}
	// Should return without panicking when interaction is not an application command.
	d.onSlashCommand(nil, &discordgo.InteractionCreate{
		Interaction: &discordgo.Interaction{
			Type: discordgo.InteractionMessageComponent,
		},
	})
}

func TestIsAdminHandlesNilGuildAndCachedState(t *testing.T) {
	ts := storage.GetTempStorage()
	var st storage.Storage = &ts
	d := &DiscordSubject{storage: &st}

	// With nil session (simulating guild lookup failure), should not panic when roles are passed.
	if d.isAdmin(nil, "user1", "guild1", []string{"role1"}) {
		t.Fatalf("expected non-admin when guild unavailable and not in storage")
	}

	// With cached guild in session state, owner and role permissions work without REST calls.
	state := discordgo.NewState()
	err := state.GuildAdd(&discordgo.Guild{
		ID:      "guild1",
		OwnerID: "owner1",
		Roles: []*discordgo.Role{
			{ID: "adminRole", Permissions: discordgo.PermissionManageGuild},
		},
	})
	if err != nil {
		t.Fatalf("GuildAdd failed: %v", err)
	}
	sess := &discordgo.Session{State: state}

	if !d.isAdmin(sess, "owner1", "guild1", nil) {
		t.Fatalf("expected guild owner to be admin")
	}
	if !d.isAdmin(sess, "user2", "guild1", []string{"adminRole"}) {
		t.Fatalf("expected member with ManageGuild role to be admin")
	}
}

func TestIsAdminMatchesRawAndLegacyMentionFormats(t *testing.T) {
	ts := storage.GetTempStorage()
	var st storage.Storage = &ts
	d := &DiscordSubject{storage: &st}
	guild := service.Guild{ServiceID: ServiceID, GuildID: "g1"}

	if err := st.SetAdmin(guild, "111"); err != nil {
		t.Fatal(err)
	}
	if err := st.SetAdmin(guild, "<@!222>"); err != nil {
		t.Fatal(err)
	}
	if err := st.SetAdmin(guild, "roleRaw"); err != nil {
		t.Fatal(err)
	}
	if err := st.SetAdmin(guild, "<@&roleLegacy>"); err != nil {
		t.Fatal(err)
	}

	if !d.isAdmin(nil, "111", "g1", nil) {
		t.Fatalf("expected raw stored user ID to match isAdmin")
	}
	if !d.isAdmin(nil, "222", "g1", nil) {
		t.Fatalf("expected legacy mention stored user ID to match isAdmin")
	}
	if !d.isAdmin(nil, "999", "g1", []string{"roleRaw"}) {
		t.Fatalf("expected raw stored role ID to match isAdmin")
	}
	if !d.isAdmin(nil, "999", "g1", []string{"roleLegacy"}) {
		t.Fatalf("expected legacy mention stored role ID to match isAdmin")
	}
	if d.isAdmin(nil, "999", "g1", []string{"otherRole"}) {
		t.Fatalf("expected non-admin user/role to return false")
	}
}

func TestLoadRequiresStorage(t *testing.T) {
	d := &DiscordSubject{}
	if err := d.Load(); err == nil {
		t.Fatalf("expected Load to fail when storage is nil")
	}

	var nilStorage storage.Storage
	d.SetStorage(&nilStorage)
	if err := d.Load(); err == nil {
		t.Fatalf("expected Load to fail when storage interface is nil")
	}
}

func TestOnMessageAndIsAdminDoNotPanicWithNilStorage(t *testing.T) {
	d := &DiscordSubject{}
	d.onMessage(nil, &discordgo.Message{
		Author:  &discordgo.User{ID: "user1", Username: "tester"},
		Content: "!help",
		GuildID: "g1",
	})
	if d.isAdmin(nil, "user1", "g1", []string{"role1"}) {
		t.Fatalf("expected non-admin when storage and guild are nil")
	}
}
