package inputs

import (
	"slices"
	"strings"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
)

// CommentAuthorKind says who a post is from. Contact posts show a mail
// glyph where a person shows initials.
type CommentAuthorKind int

const (
	AuthorPerson CommentAuthorKind = iota
	AuthorContact
	AuthorMachine
)

// AudienceKind says who may see a post: AudienceExternal (the zero value)
// is plain, AudienceGroup tints the row with its audience chip.
type AudienceKind int

const (
	AudienceExternal AudienceKind = iota
	AudienceGroup
)

// DeliveryState is the outbound state of an email-like post.
type DeliveryState int

const (
	DeliveryNone DeliveryState = iota
	DeliverySending
	DeliverySent
	DeliveryFailed
)

// AnchorKind says what a post is attached to.
type AnchorKind int

const (
	AnchorNone AnchorKind = iota
	AnchorQuote
	AnchorBlock
	AnchorDocument
	AnchorPreview
	AnchorBoard
	AnchorWidget
)

// AnchorStatus says whether an anchor still resolves in its target.
type AnchorStatus int

const (
	AnchorAttached AnchorStatus = iota
	AnchorOrphaned
)

// ResolutionState is where an anchored post or a proposal stands.
type ResolutionState int

const (
	Unresolved ResolutionState = iota
	Resolved
	Accepted
	Rejected
)

// CommentAttachment is one file chip under a post.
type CommentAttachment struct {
	Name, Size string
}

// CommentFlag is a host-set warning chip on a post (Tone is a WidgetColor
// role name such as "warning"). The widget invents none.
type CommentFlag struct {
	Label, Tone, Help string
}

// CommentProposal is a suggested change: Summary is the one-line ask,
// Detail the expandable diff (removed line, then added line).
//
// Unplaced says that the text it was about is gone: it can be rejected, and no
// longer accepted. Undecidable is for a viewer who may not decide it.
type CommentProposal struct {
	Summary, Detail       string
	Unplaced, Undecidable bool
}

// Comment is one post in a thread — the row a DiscussionSource serves.
// Body is GLFM: mentions are `[@Name](user:<id>)` links.
type Comment struct {
	ID, ParentID string
	Author       struct {
		Name, Initials, Detail string
		Kind                   CommentAuthorKind
	}
	Audience struct {
		Kind  AudienceKind
		Label string
	}
	Channel struct {
		Name    string
		Inbound bool
	}
	Body         string
	At, EditedAt time.Time
	Attachments  []CommentAttachment
	Delivery     struct {
		State  DeliveryState
		Detail string
	}
	Anchor struct {
		Kind                  AnchorKind
		Before, Target, After string
		Status                AnchorStatus
	}
	Resolution struct {
		State ResolutionState
		By    string
		At    time.Time
	}
	Proposal   *CommentProposal
	Flags      []CommentFlag
	Mine       bool
	ReplyCount int
	// What this viewer may not do with the post, or may do although it is not
	// theirs. The zero value offers Reply to everyone, Resolve on an anchored
	// post, and Edit and Delete on Mine.
	NoReply, NoResolve, CanDelete bool
}

// sameComment reports whether two posts show the same.
func sameComment(a, b Comment) bool {
	if (a.Proposal == nil) != (b.Proposal == nil) || a.Proposal != nil && *a.Proposal != *b.Proposal {
		return false
	}
	return a.ID == b.ID && a.ParentID == b.ParentID && a.Author == b.Author && a.Audience == b.Audience && a.Channel == b.Channel &&
		a.Body == b.Body && a.At.Equal(b.At) && a.EditedAt.Equal(b.EditedAt) && slices.Equal(a.Attachments, b.Attachments) &&
		a.Delivery == b.Delivery && a.Anchor == b.Anchor && slices.Equal(a.Flags, b.Flags) &&
		a.Resolution.State == b.Resolution.State && a.Resolution.By == b.Resolution.By && a.Resolution.At.Equal(b.Resolution.At) &&
		a.Mine == b.Mine && a.ReplyCount == b.ReplyCount && a.NoReply == b.NoReply && a.NoResolve == b.NoResolve && a.CanDelete == b.CanDelete
}

// Mention is a resolved @mention carried by a submission.
type Mention struct{ ID, Name string }

// DiscussionSource serves a thread's comments, flat, in display order
// (parents before their replies are not required: the widget threads by
// ParentID). Row keys are Comment.ID.
type DiscussionSource = data.PagedSource[Comment]

// DiscussionFilterer is the optional seam a source implements to honour
// the thread bar: the widget hands it the chosen filter key ("" = all)
// and the source republishes ChangeReload. The widget never filters a
// window itself.
//
// **invariant:** SetFilter("") restores the unfiltered set.
type DiscussionFilterer interface {
	SetFilter(key string)
}

// CommentSliceSource is the synchronous in-memory DiscussionSource for
// tests, local feeds and the catalog's unbound default.
//
// **invariant:** Items is only mutated through the mutators (or followed
// by Reload), so the broadcast Changes agree with the slice.
type CommentSliceSource struct {
	Items []Comment
	// Match reports whether c passes the filter key; nil passes everything.
	Match func(c Comment, key string) bool

	filter  string
	changes core.Publisher[data.Change[Comment]]
}

func (s *CommentSliceSource) Changes() *core.Publisher[data.Change[Comment]] { return &s.changes }

func (s *CommentSliceSource) visible() []Comment {
	if s.filter == "" || s.Match == nil {
		return s.Items
	}
	var out []Comment
	for _, c := range s.Items {
		if s.Match(c, s.filter) {
			out = append(out, c)
		}
	}
	return out
}

// Page serves the filtered items synchronously; limit <= 0 means all.
func (s *CommentSliceSource) Page(_ data.Key, offset, limit int, done func(data.Page[Comment], error)) {
	if done == nil {
		return
	}
	items := s.visible()
	total := len(items)
	offset = max(0, min(offset, total))
	end := total
	if limit > 0 && offset+limit < end {
		end = offset + limit
	}
	done(data.Page[Comment]{Items: append([]Comment(nil), items[offset:end]...), Total: total}, nil)
}

// SetFilter narrows the served items and republishes ChangeReload.
func (s *CommentSliceSource) SetFilter(key string) {
	s.filter = key
	s.Reload()
}

// Reload republishes the whole set.
func (s *CommentSliceSource) Reload() {
	s.changes.Publish(data.Change[Comment]{Kind: ChangeReload})
}

// Append adds c and publishes ChangeInsert.
func (s *CommentSliceSource) Append(c Comment) {
	s.Items = append(s.Items, c)
	s.changes.Publish(data.Change[Comment]{Kind: ChangeInsert, Index: len(s.Items) - 1, Key: data.Key(c.ID), Item: &c})
}

// Update replaces the item with c's ID and publishes ChangeUpdate.
func (s *CommentSliceSource) Update(c Comment) {
	for i := range s.Items {
		if s.Items[i].ID == c.ID {
			s.Items[i] = c
			s.changes.Publish(data.Change[Comment]{Kind: ChangeUpdate, Key: data.Key(c.ID), Item: &c})
			return
		}
	}
}

// Remove deletes the item and publishes ChangeRemove.
func (s *CommentSliceSource) Remove(id string) {
	for i := range s.Items {
		if s.Items[i].ID == id {
			s.Items = append(s.Items[:i], s.Items[i+1:]...)
			s.changes.Publish(data.Change[Comment]{Kind: ChangeRemove, Key: data.Key(id)})
			return
		}
	}
}

// SampleTicketComments returns realistic rows mirroring the design's Main
// board: an inbound email with an attachment, two group notes and a reply,
// a sent and a failed outbound email, and an inbound email from an
// unverified sender. Times are relative to now so labels stay stable.
func SampleTicketComments(now time.Time) []Comment {
	person := func(c *Comment, name, initials, group string) {
		c.Author.Name, c.Author.Initials, c.Author.Detail = name, initials, ""
		c.Audience.Kind, c.Audience.Label = AudienceGroup, group
	}
	var jane, priya, alex, quote, marco, follow, jane2 Comment

	jane.ID = "c1"
	jane.Author.Name, jane.Author.Kind, jane.Author.Detail = "Jane Doe", AuthorContact, "jane@acme.com"
	jane.Channel.Name, jane.Channel.Inbound = "Email", true
	jane.Body = "Hi, following up on the renewal quote. Attached is our current contract for reference."
	jane.At = now.Add(-48 * time.Hour)
	jane.Attachments = []CommentAttachment{{Name: "contract.pdf", Size: "240 KB"}}
	jane.Delivery.State, jane.Delivery.Detail = DeliverySent, "From jane@acme.com via sales@example.com"

	priya.ID = "c2"
	person(&priya, "Priya S.", "PS", "Sales")
	priya.Body = "Pricing desk confirmed we can hold last year's rate through Q1. [@Alex Chen](user:7f0c1d2e-5b1a-4c58-9a57-2f0d8c1b6a10) can you draft the revised quote?"
	priya.At = now.Add(-47 * time.Hour)
	priya.Mine = true

	alex.ID, alex.ParentID = "c3", "c2"
	person(&alex, "Alex Chen", "AC", "Sales")
	alex.Body = "On it — quote drafted, sending to Jane by EOD."
	alex.At = now.Add(-24 * time.Hour)

	quote.ID = "c4"
	quote.Author.Name, quote.Author.Initials = "Priya S.", "PS"
	quote.Channel.Name = "Email"
	quote.Body = "Hi Jane, thanks for sending the contract — here's our revised quote attached."
	quote.At = now.Add(-23 * time.Hour)
	quote.Attachments = []CommentAttachment{{Name: "quote-acme-renewal.pdf", Size: "88 KB"}}
	quote.Delivery.State, quote.Delivery.Detail = DeliverySent, "Sent to jane@acme.com, cc bob@acme.com"

	marco.ID = "c5"
	person(&marco, "Marco L.", "ML", "Sales")
	marco.Author.Detail = "Sales / EMEA"
	marco.Body = "EMEA legal wants an addendum for GDPR data residency before we countersign."
	marco.At = now.Add(-20 * time.Hour)

	follow.ID = "c6"
	follow.Author.Name, follow.Author.Initials = "Priya S.", "PS"
	follow.Channel.Name = "Email"
	follow.Body = "Following up — did the quote come through okay?"
	follow.At = now.Add(-10 * time.Hour)
	follow.Delivery.State, follow.Delivery.Detail = DeliveryFailed, "relay refused connection"

	jane2.ID = "c7"
	jane2.Author.Name, jane2.Author.Kind, jane2.Author.Detail = "Jane Doe", AuthorContact, "jane@acme-corp.co"
	jane2.Channel.Name, jane2.Channel.Inbound = "Email", true
	jane2.Body = "Yes! Just approved, send the contract for signature."
	jane2.At = now.Add(-2 * time.Hour)
	jane2.Delivery.State, jane2.Delivery.Detail = DeliverySent, "From jane@acme-corp.co via sales@example.com"
	jane2.Flags = []CommentFlag{{Label: "Unverified sender", Tone: "warning", Help: "SPF and DKIM checks did not pass for this sender."}}

	priya.ReplyCount = 1
	return []Comment{jane, priya, alex, quote, marco, follow, jane2}
}

// NewSampleCommentSource is the catalog's unbound default: the Main board
// rows behind an All/Notes/Email filter.
func NewSampleCommentSource(now time.Time) *CommentSliceSource {
	return &CommentSliceSource{
		Items: SampleTicketComments(now),
		Match: func(c Comment, key string) bool {
			switch strings.ToLower(key) {
			case "notes":
				return c.Channel.Name == ""
			case "email":
				return c.Channel.Name != ""
			}
			return true
		},
	}
}
