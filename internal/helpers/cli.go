// Package helpers provides shared utility functions used across the appman application.
package helpers

import (
	"errors"
	"io"
	"strings"

	"appman/exceptions"
	"appman/internal/sanitize"
	"appman/types"
	"github.com/AlecAivazis/survey/v2"
)

const (
	// BackOption is the special value returned when user chooses to go back
	BackOption = "← Back"
)

// AskOne wraps survey.AskOne and maps cancel/interrupt to exceptions.ErrInterrupt.
func AskOne(prompt survey.Prompt, response interface{}, opts ...survey.AskOpt) error {
	err := survey.AskOne(prompt, response, opts...)
	if err == nil {
		return nil
	}
	if isSurveyCancel(err) {
		return exceptions.ErrInterrupt
	}
	return err
}

func isSurveyCancel(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, io.EOF) {
		return true
	}
	msg := strings.ToLower(err.Error())
	for _, s := range []string{"interrupt", "cancelled", "canceled", "aborted", "eof"} {
		if strings.Contains(msg, s) {
			return true
		}
	}
	return false
}

// InteractiveSurveyOptions provides the possible configuration
// which can be passed to InteractiveSurvey.
type InteractiveSurveyOptions struct {
	Classifier string
	Array      []string
	Default    string
	Options    types.InstallOptions
	AllowBack  bool // When true, adds a "← Back" option to go to previous step
}

// InteractiveSurvey creates an interactive survey prompt for selecting from a list of options.
func InteractiveSurvey(options InteractiveSurveyOptions) (string, error) {
	userResponse := ""

	switch {
	case len(options.Array) == 0:
		logger.Debugf("Warning: Couldn't find any %ss", options.Classifier)
		return "", exceptions.ErrNoReleaseFound
	case len(options.Array) == 1:
		userResponse = options.Array[0]
	case options.Options.Silent && !options.Options.SelectFirst:
		return "", exceptions.ErrSilenceRequested
	case options.Options.SelectFirst:
		userResponse = options.Array[0]
	default:
		logger.Debugf("Preparing survey for %s selection", options.Classifier)

		// Release tags and asset names come from GitHub: show them cleaned,
		// but return the original value by index so lookups still match.
		displayOptions := make([]string, len(options.Array))
		for i, v := range options.Array {
			displayOptions[i] = sanitize.String(v)
		}
		if options.AllowBack {
			displayOptions = append(displayOptions, BackOption)
		}

		prompt := &survey.Select{
			Message: "Choose a " + options.Classifier,
			Options: displayOptions,
			Default: displayOptions[0],
		}

		var idx int
		err := AskOne(prompt, &idx)
		if err != nil {
			return "", err
		}

		if idx >= len(options.Array) {
			return BackOption, nil
		}
		userResponse = options.Array[idx]
	}

	return userResponse, nil
}
