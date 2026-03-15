package models

// PostLike represents a user's reaction (like or dislike) to a specific post
type PostLike struct {
    ID     int
    Value  int
    UserID int
    PostID int
}

// CommentLike represents a user's reaction (like or dislike) to a specific comment
type CommentLike struct {
    ID        int
    Value     int
    UserID    int
    CommentID int
}