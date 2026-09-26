// Package helpers provides shared utility functions used across the appman application.
// It includes interactive survey prompts, file operations, network checks,
// architecture filtering, and asset management utilities.
//
// This package is internal and not intended for external use.
package helpers

import (
	"appman/exceptions"
	"appman/types"
	"github.com/AlecAivazis/survey/v2"
)

// InteractiveSurveyOptions provides the possible configuration
// which can be passed to InteractiveSurvey.
type InteractiveSurveyOptions struct {
	Classifier string
	Array      []string
	Default    string
	Options    types.InstallOptions
}

// InteractiveSurvey creates an interactive survey prompt for selecting from a list of options.
// Behavior depends on the number of choices and options:
//   - Empty array: Returns ErrNoReleaseFound
//   - Single item: Returns that item immediately (no prompt)
//   - Multiple items with Silent=true and SelectFirst=false: Returns ErrSilenceRequested
//   - Multiple items with SelectFirst=true: Returns first item without prompt
//   - Multiple items (default): Presents a survey.Select prompt with the given options
//
// Parameters:
//   - options: InteractiveSurveyOptions containing the classifier name, choice array,
//     default selection, and install options for behavior control.
//
// Returns the user's selection as a string, or an error if the prompt fails or
// silence is requested with multiple choices.
func InteractiveSurvey(options InteractiveSurveyOptions) (string, error) {
	userResponse := ""

	switch {
	case len(options.Array) == 0:
		logger.Debugf("⚠️ Couldn't find any %ss", options.Classifier)
		return "", exceptions.ErrNoReleaseFound
	case len(options.Array) == 1:
		// directly select that release coz. there is only one release
		logger.Debugf("Found one %s. Selecting that as default", options.Classifier)
		userResponse = options.Array[0]
	case options.Options.Silent && !options.Options.SelectFirst:
		// user has requested silence
		// we should not prompt the user and ask for selecting an option from this
		return "", exceptions.ErrSilenceRequested
	case options.Options.SelectFirst:
		// user has requested to select the first option
		userResponse = options.Array[0]
	default:
		// there are a lot of items in the release, hmm...
		logger.Debugf("Preparing survey for %s selection", options.Classifier)
		prompt := &survey.Select{
			Message: "Choose a " + options.Classifier,
			Options: options.Array,
			Default: options.Array[0],
		}

		err := survey.AskOne(prompt, &userResponse)
		if err != nil {
			return "", err
		}
	}

	return userResponse, nil
}
