# Welsh Academy - OVH Technical Test

## Notes

* The OpenAPI has been done first, to properly architecture all endpoint and catch any potential inconsistency beforehand.
* There's not `PUT` for ingredients, because there's not much to change in the model as is.
* Every endpoint that's needed authentication is done through `Basic`, because implementing an OAuth scheme is beyond the scope of this project.