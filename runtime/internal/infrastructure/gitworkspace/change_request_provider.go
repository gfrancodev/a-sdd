package gitworkspace

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	githubExecutable   = "gh"
	gitlabExecutable   = "glab"
	gitlabHostMarker   = "gitlab"
	providerTimeout    = time.Minute
	githubViewFields   = "number,state,url,headRefOid,baseRefName,isDraft,reviewDecision,latestReviews,statusCheckRollup,mergeCommit"
	githubCheckFields  = "name,state,bucket"
	checkRunCompleted  = "COMPLETED"
	reviewStateApprove = "APPROVED"
	reviewStateChanges = "CHANGES_REQUESTED"
	problemLines       = 3
)

// passingConclusions and the maps below translate what each provider reports into the three
// answers the runtime uses: passed, pending or failed. Anything unknown counts as failed.
var (
	passingConclusions = map[string]bool{"SUCCESS": true, "NEUTRAL": true, "SKIPPED": true}
	pendingStates      = map[string]bool{"PENDING": true, "EXPECTED": true, "QUEUED": true, "IN_PROGRESS": true, "WAITING": true, "REQUESTED": true}
	passingBuckets     = map[string]bool{"pass": true, "skipping": true}
	pendingBuckets     = map[string]bool{"pending": true}
	githubStates       = map[string]string{"OPEN": entities.ChangeRequestOpen, "MERGED": entities.ChangeRequestMerged, "CLOSED": entities.ChangeRequestClosed}
	gitlabStates       = map[string]string{"opened": entities.ChangeRequestOpen, "merged": entities.ChangeRequestMerged, "closed": entities.ChangeRequestClosed, "locked": entities.ChangeRequestOpen}
	gitlabPipelines    = map[string]string{
		"success": entities.RemoteChecksPassed, "skipped": entities.RemoteChecksPassed, "failed": entities.RemoteChecksFailed, "canceled": entities.RemoteChecksFailed,
		"running": entities.RemoteChecksPending, "pending": entities.RemoteChecksPending, "created": entities.RemoteChecksPending, "waiting_for_resource": entities.RemoteChecksPending,
		"preparing": entities.RemoteChecksPending, "scheduled": entities.RemoteChecksPending, "manual": entities.RemoteChecksPending,
	}
)

type githubCheck struct {
	TypeName   string `json:"__typename"`
	Name       string `json:"name"`
	Context    string `json:"context"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
	State      string `json:"state"`
	Bucket     string `json:"bucket"`
}

type githubChangeRequest struct {
	Number         int    `json:"number"`
	State          string `json:"state"`
	URL            string `json:"url"`
	HeadRevision   string `json:"headRefOid"`
	BaseBranch     string `json:"baseRefName"`
	Draft          bool   `json:"isDraft"`
	ReviewDecision string `json:"reviewDecision"`
	LatestReviews  []struct {
		State string `json:"state"`
	} `json:"latestReviews"`
	Checks      []githubCheck `json:"statusCheckRollup"`
	MergeCommit struct {
		Revision string `json:"oid"`
	} `json:"mergeCommit"`
}

type gitlabChangeRequest struct {
	Number         int    `json:"iid"`
	State          string `json:"state"`
	URL            string `json:"web_url"`
	HeadRevision   string `json:"sha"`
	BaseBranch     string `json:"target_branch"`
	Draft          bool   `json:"draft"`
	MergeRevision  string `json:"merge_commit_sha"`
	SquashRevision string `json:"squash_commit_sha"`
	Pipeline       struct {
		Status string `json:"status"`
	} `json:"head_pipeline"`
}

type gitlabApprovals struct {
	Approved   bool `json:"approved"`
	ApprovedBy []struct {
		User struct {
			Username string `json:"username"`
		} `json:"user"`
	} `json:"approved_by"`
}

// ChangeRequestProvider reads pull requests and merge requests through the command line of
// the provider. It only reads; when the command line is missing or refuses, the answer says
// that the fact was not observed.
type ChangeRequestProvider struct {
	runner interfaces.ProcessRunner
}

// NewChangeRequestProvider creates the adapter.
func NewChangeRequestProvider(runner interfaces.ProcessRunner) *ChangeRequestProvider {
	return &ChangeRequestProvider{runner: runner}
}

// Status returns the change request of a branch.
func (p *ChangeRequestProvider) Status(ctx context.Context, query entities.ChangeRequestQuery) entities.ChangeRequest {
	readers := map[string]func(context.Context, entities.ChangeRequestQuery) entities.ChangeRequest{
		githubExecutable: p.github,
		gitlabExecutable: p.gitlab,
	}
	executable, found := p.executable(query.RemoteURL)
	if !found {
		return entities.ChangeRequest{Problem: "neither " + githubExecutable + " nor " + gitlabExecutable + " is on the search path, so pull requests, checks and reviews cannot be read"}
	}
	return readers[executable](ctx, query)
}

// executable chooses the command line by the address of the remote and by what is installed.
func (p *ChangeRequestProvider) executable(remoteURL string) (string, bool) {
	preferred := []string{githubExecutable, gitlabExecutable}
	if strings.Contains(strings.ToLower(remoteURL), gitlabHostMarker) {
		preferred = []string{gitlabExecutable}
	}
	for _, candidate := range preferred {
		if p.runner.Available(candidate) {
			return candidate, true
		}
	}
	return "", false
}

func (p *ChangeRequestProvider) github(ctx context.Context, query entities.ChangeRequestQuery) entities.ChangeRequest {
	request := entities.ChangeRequest{Provider: githubExecutable}
	output, code := p.run(ctx, query.Directory, githubExecutable, "pr", "view", query.Branch, "--json", githubViewFields)
	if code != 0 {
		return unobserved(request, githubExecutable, output, "no pull requests found")
	}
	view := githubChangeRequest{}
	if err := json.Unmarshal([]byte(jsonPart(output)), &view); err != nil {
		request.Problem = githubExecutable + " returned something that is not the pull request: " + firstLines(output)
		return request
	}
	request.Observable, request.Found = true, true
	request.Number, request.State, request.URL = strconv.Itoa(view.Number), githubStates[view.State], view.URL
	request.HeadRevision, request.MergeRevision, request.BaseBranch, request.Draft = view.HeadRevision, view.MergeCommit.Revision, view.BaseBranch, view.Draft
	request.Review = entities.ReviewPending
	for _, review := range view.LatestReviews {
		if review.State == reviewStateApprove {
			request.Approvals++
		}
	}
	if view.ReviewDecision == reviewStateApprove {
		request.Review = entities.ReviewApproved
	}
	if view.ReviewDecision == reviewStateChanges {
		request.Review = entities.ReviewChangesRequested
	}
	request.Checks, request.ChecksDetail = summarizeChecks(p.githubChecks(ctx, query, view.Checks))
	return request
}

// githubChecks returns the checks that count: the required ones when governance waits only
// for them and the provider marks any, every check otherwise.
func (p *ChangeRequestProvider) githubChecks(ctx context.Context, query entities.ChangeRequestQuery, all []githubCheck) []githubCheck {
	if !query.RequiredOnly {
		return all
	}
	output, _ := p.run(ctx, query.Directory, githubExecutable, "pr", "checks", query.Branch, "--required", "--json", githubCheckFields)
	required := []githubCheck{}
	if err := json.Unmarshal([]byte(jsonPart(output)), &required); err != nil || len(required) == 0 {
		return all
	}
	return required
}

func (p *ChangeRequestProvider) gitlab(ctx context.Context, query entities.ChangeRequestQuery) entities.ChangeRequest {
	request := entities.ChangeRequest{Provider: gitlabExecutable}
	output, code := p.run(ctx, query.Directory, gitlabExecutable, "mr", "view", query.Branch, "--output", "json")
	if code != 0 {
		return unobserved(request, gitlabExecutable, output, "no open merge request")
	}
	view := gitlabChangeRequest{}
	if err := json.Unmarshal([]byte(jsonPart(output)), &view); err != nil {
		request.Problem = gitlabExecutable + " returned something that is not the merge request: " + firstLines(output)
		return request
	}
	request.Observable, request.Found = true, true
	request.Number, request.State, request.URL = strconv.Itoa(view.Number), gitlabStates[view.State], view.URL
	request.HeadRevision, request.BaseBranch, request.Draft = view.HeadRevision, view.BaseBranch, view.Draft
	request.MergeRevision = view.MergeRevision
	if view.SquashRevision != "" {
		request.MergeRevision = view.SquashRevision
	}
	request.Checks, request.ChecksDetail = entities.RemoteChecksNone, "the merge request has no pipeline"
	if status, known := gitlabPipelines[view.Pipeline.Status]; known {
		request.Checks, request.ChecksDetail = status, "pipeline "+view.Pipeline.Status
	}
	if view.Pipeline.Status != "" && request.Checks == entities.RemoteChecksNone {
		request.Checks, request.ChecksDetail = entities.RemoteChecksFailed, "pipeline "+view.Pipeline.Status
	}
	return p.gitlabReview(ctx, query, request)
}

func (p *ChangeRequestProvider) gitlabReview(ctx context.Context, query entities.ChangeRequestQuery, request entities.ChangeRequest) entities.ChangeRequest {
	request.Review = entities.ReviewPending
	output, code := p.run(ctx, query.Directory, gitlabExecutable, "api", "projects/:fullpath/merge_requests/"+request.Number+"/approvals")
	approvals := gitlabApprovals{}
	if code != 0 || json.Unmarshal([]byte(jsonPart(output)), &approvals) != nil {
		return request
	}
	request.Approvals = len(approvals.ApprovedBy)
	if approvals.Approved && request.Approvals > 0 {
		request.Review = entities.ReviewApproved
	}
	return request
}

func (p *ChangeRequestProvider) run(ctx context.Context, directory string, arguments ...string) (string, int) {
	result, err := p.runner.Run(ctx, interfaces.ProcessRequest{Command: arguments, Directory: directory, Environment: []string{"NO_COLOR=1", "GH_PROMPT_DISABLED=1", "GH_NO_UPDATE_NOTIFIER=1", "GLAB_NO_PROMPT=1"}, Timeout: providerTimeout})
	if err != nil || result.TimedOut {
		return string(result.Output), -1
	}
	return string(result.Output), result.ExitCode
}

// unobserved separates the answer "there is no change request" from a command line that failed.
func unobserved(request entities.ChangeRequest, executable string, output string, absent string) entities.ChangeRequest {
	if strings.Contains(strings.ToLower(output), absent) {
		request.Observable = true
		return request
	}
	request.Problem = executable + " could not read the provider: " + firstLines(output)
	return request
}

// summarizeChecks reduces the checks to one answer and names the ones that hold it back.
func summarizeChecks(checks []githubCheck) (string, string) {
	failed, pending := []string{}, []string{}
	for _, check := range checks {
		name := check.Name + check.Context
		verdict := checkVerdict(check)
		if verdict == entities.RemoteChecksFailed {
			failed = append(failed, name)
		}
		if verdict == entities.RemoteChecksPending {
			pending = append(pending, name)
		}
	}
	if len(checks) == 0 {
		return entities.RemoteChecksNone, "the provider reports no check for the revision"
	}
	if len(failed) > 0 {
		return entities.RemoteChecksFailed, "failed: " + strings.Join(failed, ", ")
	}
	if len(pending) > 0 {
		return entities.RemoteChecksPending, "pending: " + strings.Join(pending, ", ")
	}
	return entities.RemoteChecksPassed, strconv.Itoa(len(checks)) + " checks passed"
}

func checkVerdict(check githubCheck) string {
	if check.Bucket != "" {
		return verdictOf(passingBuckets[check.Bucket], pendingBuckets[check.Bucket])
	}
	if check.Status != "" && check.Status != checkRunCompleted {
		return entities.RemoteChecksPending
	}
	if check.Status == checkRunCompleted {
		return verdictOf(passingConclusions[check.Conclusion], false)
	}
	return verdictOf(passingConclusions[check.State], pendingStates[check.State])
}

func verdictOf(passed bool, pending bool) string {
	if passed {
		return entities.RemoteChecksPassed
	}
	if pending {
		return entities.RemoteChecksPending
	}
	return entities.RemoteChecksFailed
}

// jsonPart returns the JSON value inside the output of a command that may print notices around it.
func jsonPart(output string) string {
	start := strings.IndexAny(output, "{[")
	end := strings.LastIndexAny(output, "}]")
	if start < 0 || end < start {
		return output
	}
	return output[start : end+1]
}

func firstLines(output string) string {
	lines := nonEmptyLines(output)
	if len(lines) > problemLines {
		lines = lines[:problemLines]
	}
	if len(lines) == 0 {
		return "no output"
	}
	return strings.Join(lines, "; ")
}
