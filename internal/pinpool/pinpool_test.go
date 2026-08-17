package pinpool_test
import ("testing"; "github.com/LYH2263/go-pinned-buf/internal/pinpool")
func TestPinStillValid(t *testing.T) {
	p := pinpool.New(8)
	a := p.Pin()
	copy(a, []byte("data"))
	p.Pin()
	p.Release()
	if a[0] != 'd' { t.Fatalf("early recycle byte=%c", a[0]) }
	p.Release()
}
