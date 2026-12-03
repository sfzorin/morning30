package db

import (
	"bytes"
	"errors"
	"testing"
	"time"
)

func TestAppleGuestAndReturningSubject(t *testing.T) {
	d, ctx := openTest(t), t.Context()
	guest, err := d.CreateGuest("guest:original", "ru")
	if err != nil {
		t.Fatal(err)
	}
	if err := d.CompleteCycleDay(guest.ID, 7, 30); err != nil {
		t.Fatal(err)
	}
	if err := d.CreateSession("before", guest.ID, time.Hour); err != nil {
		t.Fatal(err)
	}
	relay := "person@privaterelay.appleid.com"
	u, err := d.SignInApple(ctx, "one", relay, "en", guest.ID, []byte("first sealed token"))
	if err != nil || u.ID != guest.ID || u.IsGuest || u.Email != relay || u.Lang != "ru" {
		t.Fatalf("upgrade %+v, %v", u, err)
	}
	if n, err := d.Position(u.ID); n != 7 || err != nil {
		t.Fatalf("previous workout %d, %v", n, err)
	}
	if _, ok, err := d.SessionUser("before"); ok || err != nil {
		t.Fatalf("guest session survived = %t, %v", ok, err)
	}
	other, err := d.CreateGuest("guest:other", "en")
	if err != nil {
		t.Fatal(err)
	}
	again, err := d.SignInApple(ctx, "one", "", "", other.ID, []byte("new sealed token"))
	if err != nil || again != u {
		t.Fatalf("return %+v, %v", again, err)
	}
	if got, err := d.UserByID(other.ID); got != other || err != nil {
		t.Fatalf("unrelated guest %+v, %v", got, err)
	}
	if err := d.DeleteUser(u.ID); err != nil {
		t.Fatal(err)
	}
	job, err := d.NextAppleRevocation(ctx)
	if err != nil || job == nil || !bytes.Equal(job.Token, []byte("new sealed token")) {
		t.Fatalf("missing latest grant, %v", err)
	}
	if duplicate, err := d.NextAppleRevocation(ctx); duplicate != nil || err != nil {
		t.Fatalf("lease: %+v, %v", duplicate, err)
	}
	if _, err := d.SignInApple(ctx, "one", relay, "en", 0, []byte("new")); !errors.Is(err, ErrAppleRevocationPending) {
		t.Fatalf("pending revocation = %v", err)
	}
	if _, err := d.sql.Exec("UPDATE apple_revocations SET retry_after = 0"); err != nil {
		t.Fatal(err)
	}
	retry, err := d.NextAppleRevocation(ctx)
	if err != nil || retry == nil || retry.ID != job.ID {
		t.Fatalf("lost retry, %v", err)
	}
	if err := d.FinishAppleRevocation(ctx, job.ID); err != nil {
		t.Fatal(err)
	}
	fresh, err := d.SignInApple(ctx, "one", "", "en", 0, []byte("new"))
	if err != nil || fresh.IsGuest || fresh.ID == u.ID || fresh.Email != "" {
		t.Fatalf("new private profile %+v, %v", fresh, err)
	}
}

func TestAppleDoesNotAssociateAccountsByEmail(t *testing.T) {
	d, ctx := openTest(t), t.Context()
	password, err := d.CreateUser("password@example.com", "existing hash", "en", "Owner")
	if err != nil {
		t.Fatal(err)
	}
	google, err := d.SignInGoogle(ctx, GoogleIdentity{Subject: "google", Email: "google@example.com"}, 0, "en")
	if err != nil {
		t.Fatal(err)
	}
	apple, err := d.SignInApple(ctx, "existing-subject", "apple@example.com", "en", 0, []byte("existing"))
	if err != nil {
		t.Fatal(err)
	}
	guest, err := d.CreateGuest("guest:unchanged", "en")
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range []User{password, google, apple} {
		_, err := d.SignInApple(ctx, "different-"+u.Email, u.Email, "en", guest.ID, []byte("unused"))
		if !errors.Is(err, ErrEmailTaken) {
			t.Fatalf("colliding account %d = %v", u.ID, err)
		}
		if got, err := d.UserByID(u.ID); got != u || err != nil {
			t.Fatalf("owner changed: %+v, %v", got, err)
		}
		if got, err := d.UserByID(guest.ID); got != guest || err != nil {
			t.Fatalf("guest changed: %+v, %v", got, err)
		}
	}
	if _, err := d.SignInApple(ctx, "existing-subject", apple.Email, "en", password.ID, []byte("other")); !errors.Is(err, ErrIdentityConflict) {
		t.Fatalf("switching a signed-in owner: %v", err)
	}
	if got, err := d.SignInApple(ctx, "existing-subject", google.Email, "en", 0, nil); got != apple || err != nil {
		t.Fatalf("changed email altered account: %+v, %v", got, err)
	}
}

func TestAppleChallengeIsSingleUseAndBoundToOriginalSession(t *testing.T) {
	d, ctx := openTest(t), t.Context()
	cookie, session := []byte("cookie"), []byte("session")
	if err := d.StartAppleChallenge(ctx, cookie, session, 41, "nonce"); err != nil {
		t.Fatal(err)
	}
	for _, variant := range []struct {
		cookie, session []byte
		viewer          int64
	}{
		{[]byte("wrong"), session, 41}, {cookie, []byte("wrong"), 41}, {cookie, session, 0},
	} {
		if _, err := d.TakeAppleChallenge(ctx, variant.cookie, variant.session, variant.viewer); err == nil {
			t.Fatal("unrelated session consumed challenge")
		}
	}
	if nonce, err := d.TakeAppleChallenge(ctx, cookie, session, 41); nonce != "nonce" || err != nil {
		t.Fatalf("challenge %q, %v", nonce, err)
	}
	if _, err := d.TakeAppleChallenge(ctx, cookie, session, 41); err == nil {
		t.Fatal("reused nonce")
	}
	if err := d.StartAppleChallenge(ctx, cookie, session, 41, "new"); err != nil {
		t.Fatal(err)
	}
	if _, err := d.sql.Exec("UPDATE apple_challenges SET expires_at = unixepoch() - 1"); err != nil {
		t.Fatal(err)
	}
	if _, err := d.TakeAppleChallenge(ctx, cookie, session, 41); err == nil {
		t.Fatal("accepted expired nonce")
	}
}
