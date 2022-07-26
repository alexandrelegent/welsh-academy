# Welsh Academy - OVH Technical Test

## Notes

* The OpenAPI has been done first, to properly architecture all endpoint and catch any potential inconsistency beforehand. It's clearly not the must fun to begin with, but it is already useful to me.
* There's not `PUT` for ingredients, because there's not much to change in the model as is.
* Every endpoint that's needed authentication is done through `Basic`, because implementing an OAuth scheme is beyond the scope of this project.
* Only `CHEDDAR_LOVER` can add, update or delete ingredients and recipes because it is what I understand of the subject.
* I didn't see any reason to block listing of ingredients and recipes to authenticated user, so I didn't. If we go to an online recipe website, we don't have to create an account to this there content.
* Make all "testing" constants into the package constants, however in a real world applications, this would not exists.

### Dependencies

#### Gin

I choose gin because it seems to be by far the most popular web framework for go out there.
By quick lookups to documentation and videos online, it seems to respond pretty correctly to all the need I had for this project.

#### GORM

I choose GORM because it's the first one that pop up when we type `golang orm` in DuckDuckGo.
