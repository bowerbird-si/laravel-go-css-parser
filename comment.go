// Provenance: ported from sabberworm/php-css-parser v9.5.0 (MIT).

package cssparser

import "slices"

// Commentable is implemented by AST nodes that carry attached CSS comments.
// Matches PHP's Sabberworm\CSS\Comment\Commentable.
type Commentable interface {
	// Comments returns the comments attached to this node.
	Comments() []*Comment
	// AddComments appends comments to this node.
	AddComments(comments []*Comment)
	// SetComments replaces the comments attached to this node.
	SetComments(comments []*Comment)
}

// Comment represents a CSS /* ... */ comment without the surrounding delimiters.
// Matches PHP's Sabberworm\CSS\Comment\Comment.
type Comment struct {
	position
	text string
}

// NewComment creates a Comment with optional 1-based line number.
// Matches PHP's Comment::__construct.
func NewComment(text string, lineNumber ...int) *Comment {
	line := 0
	if len(lineNumber) > 0 {
		line = lineNumber[0]
	}
	return &Comment{
		position: makePosition(line, -1),
		text:     text,
	}
}

// Comment returns the comment body text without /* and */.
// Matches PHP's Comment::getComment.
func (c *Comment) Comment() string {
	return c.text
}

// SetComment replaces the comment body text.
// Matches PHP's Comment::setComment.
func (c *Comment) SetComment(text string) {
	c.text = text
}

// Render renders the comment wrapped in /* and */.
// Matches PHP's Comment::render.
func (c *Comment) Render(_ *OutputFormat) (string, error) {
	return "/*" + c.text + "*/", nil
}

type commentContainer struct {
	comments []*Comment
}

// Comments returns a copy of the comments slice attached to this node.
// Matches PHP's CommentContainer::getComments.
func (c *commentContainer) Comments() []*Comment {
	return slices.Clone(c.comments)
}

// AddComments appends comments to this node.
// Matches PHP's CommentContainer::addComments.
func (c *commentContainer) AddComments(comments []*Comment) {
	c.comments = append(c.comments, comments...)
}

// SetComments replaces the comments attached to this node.
// Matches PHP's CommentContainer::setComments.
func (c *commentContainer) SetComments(comments []*Comment) {
	c.comments = slices.Clone(comments)
}
