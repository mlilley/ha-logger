package rules

import (
	"strings"

	"github.com/mlilley/ha-logger/internal"
	"github.com/mlilley/ha-logger/internal/config"
)

type RuleService struct {
	cfg *config.Config
}

// Rules must have an action, and may have one or more matching conditions.
// Conditions match when corresponding entity property matches any value in list.
// Multiple conditions match when all conditions match.
// Rules without a condition for a specific property match anything for that property.
// Rules without any conditions match everything.
// Rules fall through when not matched, and reject if reach end of chain without matching.

func NewRuleService(cfg *config.Config) *RuleService {
	return &RuleService{
		cfg: cfg,
	}
}

// Returns true if rule chain accepts, false otherwise
func (s *RuleService) Accepts(entity *internal.Entity) bool {
	for _, rule := range s.cfg.Rules {
		if rule.Action == nil {
			continue
		}
		if matches := s.test(entity, rule); matches {
			return *rule.Action == config.RuleActionAccept
		}
	}
	return false
}

// Returns True when rule matches, false when it doesn't
func (s *RuleService) test(entity *internal.Entity, rule *config.RuleConfig) (matches bool) {
	if rule.EntityId == nil &&
		rule.DeviceId == nil &&
		rule.Domain == nil &&
		rule.StateClass == nil &&
		rule.DeviceName == nil &&
		rule.DeviceClass == nil {
		return true
	}
	return s.contains(rule.EntityId, entity.Id) &&
		s.contains(rule.DeviceId, entity.DeviceId) &&
		s.contains(rule.Domain, entity.Domain) &&
		s.contains(rule.StateClass, entity.StateClass) &&
		s.contains(rule.DeviceName, entity.DeviceName) &&
		s.contains(rule.DeviceClass, entity.DeviceClass)
}

func (s *RuleService) contains(values *[]string, value string) bool {
	if values == nil {
		return true
	}
	valueDown := strings.ToLower(value)
	for _, v := range *values {
		if strings.ToLower(v) == valueDown {
			return true
		}
	}
	return false
}
