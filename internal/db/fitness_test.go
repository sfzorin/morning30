package db

import "testing"

func TestFitnessProfileAndTests(t *testing.T) {
	d := openTest(t)
	u, err := d.CreateUser("fit@example.com", "hash", "ru", "Fit")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok, err := d.FitnessProfile(u.ID); err != nil || ok {
		t.Fatalf("new user has a profile: %v %v", ok, err)
	}
	if err := d.SaveFitnessProfile(u.ID, FitnessProfile{Age: 41, Height: 180, Weight: 82, Concerns: "back"}); err != nil {
		t.Fatal(err)
	}
	if err := d.SaveFitnessProfile(u.ID, FitnessProfile{Child: true, Age: 9, Concerns: "feet"}); err != nil {
		t.Fatal(err)
	}
	p, ok, err := d.FitnessProfile(u.ID)
	if err != nil || !ok || !p.Child || p.Age != 9 || p.Height != 0 || p.Concerns != "feet" {
		t.Fatalf("profile = %+v %v %v", p, ok, err)
	}
	for _, test := range []FitnessTest{
		{PushUps: 12, Squats: 34, PlankSec: 72, PullUps: 0, Score: 40},
		{PushUps: 12, Squats: 34, PlankSec: 72, PullUps: -1, Score: 57},
	} {
		if _, err := d.AddFitnessTest(u.ID, test); err != nil {
			t.Fatal(err)
		}
	}
	tests, err := d.FitnessTests(u.ID, 2)
	if err != nil || len(tests) != 2 || tests[0].Score != -1 || tests[1].Score != 40 || tests[0].PullUps != -1 {
		t.Fatalf("tests = %+v %v", tests, err)
	}
	if tests[0].TakenAt.IsZero() {
		t.Fatal("no time")
	}
}

func TestSetMissingFitnessAge(t *testing.T) {
	d := openTest(t)
	u, err := d.CreateUser("age@example.test", "hash", "en", "Test")
	if err != nil {
		t.Fatal(err)
	}
	for _, age := range []int{-1, 0, 2, 111} {
		if err := d.SetMissingFitnessAge(u.ID, age); err == nil {
			t.Fatalf("accepted invalid age %d", age)
		}
	}
	if _, ok, err := d.FitnessProfile(u.ID); ok || err != nil {
		t.Fatalf("invalid age created a profile: %v, %v", ok, err)
	}
	check := func(age int, want FitnessProfile) {
		t.Helper()
		if err := d.SetMissingFitnessAge(u.ID, age); err != nil {
			t.Fatal(err)
		}
		got, ok, err := d.FitnessProfile(u.ID)
		if err != nil || !ok || got != want {
			t.Fatalf("set age %d: profile = %+v, %v, %v; want %+v", age, got, ok, err, want)
		}
	}
	check(3, FitnessProfile{Age: 3})
	check(40, FitnessProfile{Age: 3})

	p := FitnessProfile{Height: 178, Weight: 70, Concerns: "back,knees"}
	if err := d.SaveFitnessProfile(u.ID, p); err != nil {
		t.Fatal(err)
	}
	p.Age = 110
	check(110, p)
	check(30, p)

	p.Child, p.Age = true, 0
	if err := d.SaveFitnessProfile(u.ID, p); err != nil {
		t.Fatal(err)
	}
	check(30, p)
}
