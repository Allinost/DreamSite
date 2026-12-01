package identity_test

import (
	"context"
	"testing"

	"dreamsite/backend/internal/identity"
)

func TestSaveAndLoad(t *testing.T) {
	service := identity.NewService(identity.NewMemoryStore())
	ctx := context.Background()

	saved, err := service.Save(ctx, "rabbit-house", identity.Identity{
		User: identity.User{
			DisplayName: "兔兔",
			Note:        "面包色兔兔",
		},
		Character: identity.Character{
			Name:    "狗狗女王",
			Tagline: "白色毛茸茸",
			Stats: []identity.Stat{
				{Label: " jiojio ", Value: " 9 只 "},
				{Label: "", Value: "ignored"},
			},
		},
		Welcome: identity.Welcome{
			Greeting:    "兔兔，你来了。",
			Suggestions: []string{" 摸头 ", ""},
		},
	})

	if err != nil {
		t.Fatalf("save: %v", err)
	}

	if saved.User.Initials != "兔" || saved.Character.Initials != "狗" {
		t.Fatalf("unexpected initials: %+v %+v", saved.User, saved.Character)
	}

	if saved.Character.Stats[0].Label != "jiojio" || len(saved.Character.Stats) != 1 {
		t.Fatalf("unexpected stats: %+v", saved.Character.Stats)
	}

	if len(saved.Welcome.Suggestions) != 1 || saved.Welcome.Suggestions[0] != "摸头" {
		t.Fatalf("unexpected suggestions: %+v", saved.Welcome.Suggestions)
	}

	loaded, found, err := service.Get(ctx, "rabbit-house")

	if err != nil || !found {
		t.Fatalf("get: %v found=%v", err, found)
	}

	if loaded.User.DisplayName != "兔兔" || loaded.Character.Name != "狗狗女王" {
		t.Fatalf("unexpected identity: %+v", loaded)
	}
}

func TestValidation(t *testing.T) {
	service := identity.NewService(identity.NewMemoryStore())

	if _, err := service.Save(context.Background(), "site", identity.Identity{
		Character: identity.Character{Name: "狗狗女王"},
	}); err == nil {
		t.Fatal("expected user.displayName error")
	}

	if _, err := service.Save(context.Background(), "site", identity.Identity{
		User: identity.User{DisplayName: "兔兔"},
	}); err == nil {
		t.Fatal("expected character.name error")
	}
}

func TestDefaults(t *testing.T) {
	service := identity.NewService(identity.NewMemoryStore())

	saved, err := service.Save(context.Background(), "site", identity.Identity{
		User:      identity.User{DisplayName: "兔兔"},
		Character: identity.Character{Name: "狗狗女王"},
	})

	if err != nil {
		t.Fatalf("save: %v", err)
	}

	if saved.Welcome.Greeting != "兔兔，你来了。" {
		t.Fatalf("unexpected default greeting: %q", saved.Welcome.Greeting)
	}

	if saved.Character.Status != "在线" {
		t.Fatalf("unexpected default status: %q", saved.Character.Status)
	}
}
