You can set the privacy settings of a single post (set who can / can't see the post). <br/>
Currently supported in:<br/>
- `Feed`
- `Photo`
- `Video`

You have <b>2 options</b> to define privacy. 
- Use **basic** settings
- Use **custom** setting

#### Basic settings

Use one of the following predefined privacy settings: 
- `EVERYONE`
- `ALL_FRIENDS`
- `FRIENDS_OF_FRIENDS`
- `SELF`

Build `Privacy` instance:
``` java
Privacy privacy = new Privacy.Builder()
	.setPrivacySettings(PrivacySettings.FRIENDS_OF_FRIENDS)
	.build();
```

Set to `Photo`, `Video` or `Feed` and publish:
``` java
Photo photo = new Photo.Builder()
	.setPrivacy(privacy)
	...
	.build();

// Publish photo
mSimpleFacebook.publish(photo, onPublishListener);
```

#### Custom settings
Use `CUSTOM` and select the users, friendlists to be in allowed or/and denied lists. 

Build `Privacy` instance:
``` java
Privacy privacy = new Privacy.Builder()
	.setPrivacySettings(PrivacySettings.CUSTOM)
	.addAllowed("630243197") 
	.addAllowed(Collection<String>) 
	.addAllowed(PrivacySettings.ALL_FRIENDS)
	.addDenied("1456233371") 
	.addDenied(Collection<String>)
	.build();
```
> You can combine and define users, friendlist to be in allowed and denied lists without limits. Just don't forget to set `CUSTOM`.
See javadocs for additional details.