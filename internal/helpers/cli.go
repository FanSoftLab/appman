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

const (
	// BackOption is the special value returned when user chooses to go back
	BackOption = "← Back"
)

// AskOne wraps survey.AskOne and converts interrupt errors to exceptions.ErrInterrupt.
func AskOne(prompt survey.Prompt, response interface{}, opts ...survey.AskOpt) error {
	err := survey.AskOne(prompt, response, opts...)
	if err != nil {
		// survey.ErrInterrupt may not exist in newer versions; check by error message
		if err.Error() == "interrupt" {
			return exceptions.ErrInterrupt
		}
	}
	return err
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
// Behavior depends on the number of choices and options:
//   - Empty array: Returns ErrNoReleaseFound
//   - Single item: Returns that item immediately (no prompt)
//   - Multiple items with Silent=true and SelectFirst=false: Returns ErrSilenceRequested
//   - Multiple items with SelectFirst=true: Returns first item without prompt
//   - Multiple items (default): Presents a survey.Select prompt with the given options
//
// If AllowBack is true, a "← Back" option is added. When selected, returns BackOption
// to signal the caller to go back to the previous step.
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
		logger.Debugf("Warning: Couldn't find any %ss", options.Classifier)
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
		
		// Build options array, adding "← Back" if AllowBack is true
		displayOptions := make([]string, len(options.Array))
		copy(displayOptions, options.Array)
		if options.AllowBack {
			displayOptions = append(displayOptions, BackOption)
		}

		prompt := &survey.Select{
			Message: "Choose a " + options.Classifier,
			Options: displayOptions,
			Default: options.Array[0],
		}

		err := AskOne(prompt, &userResponse)
		if err != nil {
			return "", err
		}
		
		// Check if user selected "← Back"
		if options.AllowBack && userResponse == BackOption {
			return BackOption, nil
		}
	}

	return userResponse, nil
}
