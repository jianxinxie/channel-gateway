package douyin

import "time"

type MockProvider struct {
	failSend bool
	now      func() time.Time
}

func NewMockProvider() *MockProvider {
	return &MockProvider{
		now: func() time.Time { return time.Now().UTC() },
	}
}

func (p *MockProvider) Code() string {
	return "douyin"
}

func (p *MockProvider) SetFailSend(fail bool) {
	p.failSend = fail
}
