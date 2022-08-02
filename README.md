# Welsh Academy - OVH Technical Test

## Notes

* The OpenAPI has been done first, to properly architecture all endpoint and catch any potential inconsistency
  beforehand. It's clearly not the must fun to begin with, but it is already useful to me.
* There's not `PUT` for ingredients, because there's not much to change in the model as is.
* Every endpoint that's needed authentication is done through `Basic`, because implementing an OAuth scheme is beyond
  the scope of this project.
* Only `CHEDDAR_LOVER` can add, update or delete ingredients and recipes because it is what I understand of the subject.
* I didn't see any reason to block listing of ingredients and recipes to authenticated user, so I didn't. If we go to an
  online recipe website, we don't have to create an account to this there content.
* I make a lot of "testing" constants into the package constants, however in a real world applications, this would not
  exist.
* Multiple things bugs me in Go, but especially the fact that we can pass a pointer of anything (including a somewhat
  local variable) and move it basically anywhere. I'd like to know how the runtime manage all that memory, and I'm
  suspecting that some of it will eventually leak in my program.
* I had troubles to define a number of constants without having dependencies cycle, therefore there probably a lot of
  strings that are duplicated in the code (to retrieve value from context for example). I know that this is bad.
* I think dependency cycle will prevent me from having a direct links to user starred recipe has a `[]Recipe`
* Ok, dependency cycle was so bad that I was forced to entirely restructured the project to a more classical MVC (before
  it was the same but classified by "resource", ex: a dir `User` with inside a `user.go`, `controller.go`, `request.go`
  and `response.go`)
* Missing a proper validation framework

### Dependencies

#### Gin

I choose gin because it seems to be by far the most popular web framework for go out there.
By quick lookups to documentation and videos online, it seems to respond pretty correctly to all the need I had for this
project.

#### GORM

I choose GORM because it's the first one that pop up when we type `golang orm` in DuckDuckGo.

#### Testify Assert

I began to code all the assertion needed by myself, mainly because I didn't want to add another library to the project,
because it could be done pretty quickly and finally because I really wanted to avoid all the `if ... t.Fail()`. However
I quickly realized that without any error message, it will be pretty complicated to debug all the tests, so in order to
have it quickly I decided to import this lib that works pretty well.