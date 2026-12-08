package commands_test

import (
	"context"
	"slices"
	"testing"

	"github.com/scaleway/scaleway-cli/v2/commands"
	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/args"
	"github.com/stretchr/testify/assert"
)

// Every argument declared in the ArgSpecs of a command must exist in its ArgsType.
// Otherwise the argument is listed in the help of the command but rejected by the parser.
func Test_ArgSpecsMatchArgsType(t *testing.T) {
	// Arguments that are known to be missing from the ArgsType of their command.
	// Do not add to this list: fix the command, then remove its entry.
	knownMismatches := map[string][]string{
		// The fields of the SDK type are named Project and Organization.
		"scw instance image create": {
			"additional-volumes.{index}.project-id",
			"additional-volumes.{index}.organization-id",
		},
		// Pending #7027.
		"scw baremetal server create": {
			"option-ids.{index}",
			"protected",
			"user-data",
			"commitment-period",
		},
		// Empty ArgSpec left in the command.
		"scw registry docker-helper erase": {
			"",
		},
		// The field is named CliDB, the arg name resolves to CliDb.
		"scw rdb instance connect": {
			"cli-db",
		},
		// Pending #7026, like the other domain commands below.
		"scw domain order buy": {
			"owner-contact.vat-identification-code",
			"owner-contact.company-identification-code",
			"administrative-contact.vat-identification-code",
			"administrative-contact.company-identification-code",
			"technical-contact.vat-identification-code",
			"technical-contact.company-identification-code",
		},
		"scw domain order transfer": {
			"owner-contact.vat-identification-code",
			"owner-contact.company-identification-code",
			"administrative-contact.vat-identification-code",
			"administrative-contact.company-identification-code",
			"technical-contact.vat-identification-code",
			"technical-contact.company-identification-code",
		},
		"scw domain order trade": {
			"new-owner-contact.vat-identification-code",
			"new-owner-contact.company-identification-code",
		},
		"scw domain contact check-compatibility": {
			"owner-contact.vat-identification-code",
			"owner-contact.company-identification-code",
			"administrative-contact.vat-identification-code",
			"administrative-contact.company-identification-code",
			"technical-contact.vat-identification-code",
			"technical-contact.company-identification-code",
		},
		"scw domain contact update": {
			"vat-identification-code",
			"company-identification-code",
		},
		"scw domain domain update": {
			"technical-contact.vat-identification-code",
			"technical-contact.company-identification-code",
			"owner-contact.vat-identification-code",
			"owner-contact.company-identification-code",
			"administrative-contact.vat-identification-code",
			"administrative-contact.company-identification-code",
		},
		// The custom endpoint type has no PublicNetwork field.
		"scw redis cluster create": {
			"endpoints.{index}.public-network",
		},
		// The field is named ContextName.
		"scw mnq nats create-context": {
			"name",
		},
		// Pending #7026.
		"scw workflows definition create": {
			"cron-schedule.timezone-identifier",
		},
		"scw workflows definition update": {
			"cron-schedule.timezone-identifier",
		},
	}

	// Beta mode adds the commands that are only registered with it.
	ctx := core.InjectMeta(context.Background(), &core.Meta{BetaMode: true})

	for _, cmd := range commands.GetCommands(ctx).GetAll() {
		commandLine := cmd.GetCommandLine("scw")
		for _, argSpec := range cmd.ArgSpecs {
			if slices.Contains(knownMismatches[commandLine], argSpec.Name) {
				continue
			}

			_, err := args.GetArgType(cmd.ArgsType, argSpec.Name)
			assert.NoError(t, err, "%s: argument %q", commandLine, argSpec.Name)
		}
	}
}
