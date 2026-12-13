/*
Package compost is a semi-thin layer on top of the Docker Compose SDK (as well
as on the standard Docker Go client) to easily build, “up” and “down” compose
projects. It especially hides the gory details of how to stream the output of
containers, just [io.Writer] and [io.Reader] like with stand-alone (morbid)
container.

# Trivia

As with this module in general, “compost” is a pun on “compose” and follows the
theme set by “morbyd”. Or maybe we should have named it “decompose” instead?
*/
package compost
