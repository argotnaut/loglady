package types

import "fmt"

type ColorizerInitError struct {
	ColorizationRule ColorizationRule
	Err              error
}

func (e ColorizerInitError) Error() string {
	ruleString := "nil"
	if e.ColorizationRule.Rule != nil {
		ruleString = e.ColorizationRule.Rule.String()
	}
	return fmt.Sprintf("error initializing colorization rule '%s' with ansi code %+v: %+v",
		ruleString,
		e.ColorizationRule.Style,
		e.Err,
	)
}
