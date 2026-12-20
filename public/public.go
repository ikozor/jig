package public

// Router registers routes in the public group.
type Router struct{}

// Handle is the data access given to public handlers. It is insert-only:
// it can read public data and create core records through the public-write
// primitive, and nothing else.
type Handle struct{}
