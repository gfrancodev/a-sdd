package errors

import "net/http"

const (
	HarnessUnknown           Identifier = "HARNESS_UNKNOWN"
	PackageFailed            Identifier = "PACKAGE_FAILED"
	InstallFailed            Identifier = "INSTALL_FAILED"
	HookPayloadInvalid       Identifier = "HOOK_PAYLOAD_INVALID"
	HookDispatchRefused      Identifier = "HOOK_DISPATCH_REFUSED"
	AdapterInvalid           Identifier = "ADAPTER_INVALID"
	InstallDirectoryRequired Identifier = "INSTALL_DIRECTORY_REQUIRED"
	InstallScopeUnsupported  Identifier = "INSTALL_SCOPE_UNSUPPORTED"
	InstallManifestMissing   Identifier = "INSTALL_MANIFEST_MISSING"
)

// adapterExitHarnessBlock is the exit code that the harnesses with shell hooks read as
// "block this action": Claude Code, Codex, Copilot, Cursor and Grok Build.
const adapterExitHarnessBlock = 2

var adapterErrors = []Definition{
	{Code: 2300, Identifier: HarnessUnknown, Message: "The harness is not supported.", Description: "No adapter exists for the given harness identifier.", Severity: SeverityLow, Status: http.StatusNotFound, ExitCode: ExitUsage},
	{Code: 2301, Identifier: PackageFailed, Message: "The package could not be built.", Description: "A template failed to render or a file could not be written.", Severity: SeverityMedium, Status: http.StatusUnprocessableEntity, ExitCode: ExitCannotCreate},
	{Code: 2302, Identifier: InstallFailed, Message: "The installation could not finish.", Description: "A target of the installation could not be written or verified.", Severity: SeverityMedium, Status: http.StatusUnprocessableEntity, ExitCode: ExitCannotCreate},
	{Code: 2303, Identifier: HookPayloadInvalid, Message: "The hook payload of the harness is invalid.", Description: "The harness sent a payload the adapter cannot interpret.", Severity: SeverityLow, Status: http.StatusUnprocessableEntity, ExitCode: ExitDataError},
	{Code: 2304, Identifier: HookDispatchRefused, Message: "The harness hook is refused.", Description: "A guard event of an unknown harness or an unknown guard event cannot be judged, so the hook fails closed with the exit code the harnesses read as a block.", Severity: SeverityHigh, Status: http.StatusForbidden, ExitCode: adapterExitHarnessBlock},
	{Code: 2305, Identifier: AdapterInvalid, Message: "The adapter of the harness is invalid.", Description: "The adapter document names a step, a template or a source the runtime cannot use.", Severity: SeverityMedium, Status: http.StatusUnprocessableEntity, ExitCode: ExitConfiguration},
	{Code: 2306, Identifier: InstallDirectoryRequired, Message: "The installation needs an explicit directory.", Description: "The runtime never guesses a location inside the home of the user, so the directory must be given.", Severity: SeverityLow, Status: http.StatusBadRequest, ExitCode: ExitUsage},
	{Code: 2307, Identifier: InstallScopeUnsupported, Message: "The harness has no installation for this scope.", Description: "The adapter declares no target for the scope that was asked.", Severity: SeverityLow, Status: http.StatusBadRequest, ExitCode: ExitUsage},
	{Code: 2308, Identifier: InstallManifestMissing, Message: "Nothing is installed for this harness in the directory.", Description: "The directory holds no installation manifest of the harness, so nothing can be removed safely.", Severity: SeverityLow, Status: http.StatusNotFound, ExitCode: ExitNoInput},
}
