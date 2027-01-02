package carbon

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDiffForHumans_Danish(t *testing.T) {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)
	defer ClearTestNow()

	assert.Equal(t, "for 3 dage siden", reference.SubDays(3).SetLocale("da").DiffForHumans())
	assert.Equal(t, "for 1 time siden", reference.SubHours(1).SetLocale("da").DiffForHumans())
	assert.Equal(t, "om 3 dage", reference.AddDays(3).SetLocale("da").DiffForHumans())
	assert.Equal(t, "3 dage før", reference.SubDays(3).SetLocale("da").DiffForHumans(reference))
	assert.Equal(t, "3 dage efter", reference.AddDays(3).SetLocale("da").DiffForHumans(reference))
}
