package mqtt

import (
	"testing"
	"time"
)

func TestDecode(t *testing.T) {
	now := time.Now().UTC()
	r, live, err := Decode("S1", []byte(`{"sensor_id":"S1","temp":0,"battery":50}`), now)
	if err != nil || !live || r.Temp != 0 || !r.Timestamp.Equal(now) {
		t.Fatal(r, live, err)
	}
	for _, bad := range []string{
		`{"sensor_id":"S2","temp":1,"battery":50}`, // spoofed id
		`{"sensor_id":"S1","battery":50}`,          // missing temp must not read as 0
		`{"sensor_id":"S1","temp":200,"battery":50}`,
		`nope`,
	} {
		if _, _, err := Decode("S1", []byte(bad), now); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}
