package paging

import "testing"

func TestResolveDefaults(t *testing.T) {
	current, size, err := Resolve(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if current != 1 || size != 10 {
		t.Fatalf("got current=%d size=%d", current, size)
	}
}

func TestResolveRejectsExplicitZero(t *testing.T) {
	zero := int64(0)
	tests := []struct {
		name    string
		current *int64
		size    *int64
	}{
		{name: "current", current: &zero},
		{name: "size", size: &zero},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, _, err := Resolve(tt.current, tt.size); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestResolveAllowsIndependentDefaults(t *testing.T) {
	value := int64(25)
	current, size, err := Resolve(&value, nil)
	if err != nil {
		t.Fatal(err)
	}
	if current != 25 || size != 10 {
		t.Fatalf("got current=%d size=%d", current, size)
	}

	current, size, err = Resolve(nil, &value)
	if err != nil {
		t.Fatal(err)
	}
	if current != 1 || size != 25 {
		t.Fatalf("got current=%d size=%d", current, size)
	}
}

func TestPages(t *testing.T) {
	tests := []struct {
		total int64
		size  int
		want  int64
	}{
		{total: 0, size: 10, want: 0},
		{total: 1, size: 10, want: 1},
		{total: 10, size: 10, want: 1},
		{total: 11, size: 10, want: 2},
	}
	for _, tt := range tests {
		if got := Pages(tt.total, tt.size); got != tt.want {
			t.Fatalf("Pages(%d, %d)=%d, want %d", tt.total, tt.size, got, tt.want)
		}
	}
}
