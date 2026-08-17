package pinpool
type Pool struct { buf []byte; refs int }
func New(size int) *Pool { return &Pool{buf: make([]byte, size)} }
func (p *Pool) Pin() []byte { p.refs++; return p.buf }
func (p *Pool) Release() {
	for i := range p.buf { p.buf[i] = 0 }
	if p.refs > 0 { p.refs-- }
}
