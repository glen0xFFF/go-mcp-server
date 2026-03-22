package service

import "time"

type TimeService struct {
	clock Clock
}

type TimeInfo struct {
	UTC  string
	Unix int64
}

func NewTimeService() TimeService {
	return TimeService{clock: SystemClock{}}
}

func NewTimeServiceWithClock(clock Clock) TimeService {
	if clock == nil {
		clock = SystemClock{}
	}
	return TimeService{clock: clock}
}

func (s TimeService) CurrentUTC() TimeInfo {
	now := s.clock.Now().UTC()
	return TimeInfo{
		UTC:  now.Format(time.RFC3339),
		Unix: now.Unix(),
	}
}
