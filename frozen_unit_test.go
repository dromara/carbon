package carbon

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

type FrozenSuite struct {
	suite.Suite
}

func TestFrozenSuite(t *testing.T) {
	suite.Run(t, new(FrozenSuite))
}

func (s *FrozenSuite) TestSetTestNow() {
	now := Parse("2020-08-05")

	SetTestNow(nil)
	s.NotEqual(now, Now())

	SetTestNow(now)
	s.Equal("2020-08-05", Now().ToDateString())
	s.Equal("2020-08-04", Yesterday().ToDateString())
	s.Equal("2020-08-06", Tomorrow().ToDateString())
	s.Equal("just now", Now().DiffForHumans())
	s.Equal("1 day ago", Yesterday().DiffForHumans())
	s.Equal("1 day from now", Tomorrow().DiffForHumans())
	s.Equal("2 months from now", Parse("2020-10-05").DiffForHumans())
	s.Equal("2 months before", now.DiffForHumans(Parse("2020-10-05")))
	s.True(IsTestNow())

	ClearTestNow()
	s.Equal(time.Now().In(time.UTC).Format(DateLayout), Now().ToDateString())
	s.Equal(time.Now().In(time.UTC).Add(time.Hour*-24).Format(DateLayout), Yesterday().ToDateString())
	s.Equal(time.Now().In(time.UTC).Add(time.Hour*24).Format(DateLayout), Tomorrow().ToDateString())
	s.False(IsTestNow())
}

func (s *FrozenSuite) TestSetTestNowSnapshotsInput() {
	start := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(start)
	s.T().Cleanup(ClearTestNow)

	start.SetDate(2020, 9, 1)
	s.Equal("2020-08-05 13:14:15", Now(UTC).ToDateTimeString())

	Sleep(time.Second)
	s.Equal("2020-08-05 13:14:16", Now(UTC).ToDateTimeString())
	s.Equal("2020-09-01 13:14:15", start.ToDateTimeString())
}

func TestNowWhileMutatingFrozenInput(t *testing.T) {
	start := Parse("2020-08-05 13:14:15", UTC)
	want := start.StdTime()
	SetTestNow(start)
	t.Cleanup(ClearTestNow)

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			start.SetDay(1 + i%28)
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			if got := Now(UTC).StdTime(); !got.Equal(want) {
				t.Errorf("frozen time = %s, want %s", got, want)
				return
			}
		}
	}()
	wg.Wait()
}

func TestNowWhileClearingTestNow(t *testing.T) {
	frozen := Parse("2020-08-05")
	t.Cleanup(ClearTestNow)

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 20000; i++ {
			SetTestNow(frozen)
			ClearTestNow()
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 20000; i++ {
			if Now().IsInvalid() {
				t.Error("Now returned an invalid time while the frozen clock was being cleared")
				return
			}
		}
	}()
	wg.Wait()
}

func TestSleepConcurrentFrozenClock(t *testing.T) {
	start := time.Date(2020, time.August, 5, 0, 0, 0, 0, time.UTC)
	SetTestNow(CreateFromStdTime(start))
	t.Cleanup(ClearTestNow)
	var wg sync.WaitGroup
	ready := make(chan struct{})
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-ready
			for j := 0; j < 100; j++ {
				Sleep(time.Second)
				Now()
			}
		}()
	}
	close(ready)
	wg.Wait()
	if got := Now().StdTime(); !got.Equal(start.Add(400 * time.Second)) {
		t.Errorf("frozen time = %s, want %s", got, start.Add(400*time.Second))
	}
}
