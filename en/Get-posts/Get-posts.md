Initialize callback listener:
``` java
OnPostsListener onPostsListener = new OnPostsListener() {			
	@Override
	public void onComplete(List<Post> posts) {
		Log.i(TAG, "Number of posts = " + posts.size());
	}
	
	/* 
	 * You can override other methods here: 
	 * onThinking(), onFail(String reason), onException(Throwable throwable)
	 */		
};
```

Get all posts and feeds that are shown on my wall:
``` java
mSimpleFacebook.getPosts(onPostsListener);
```

Get all posts and feeds that are shown specific entity wall:
- `Profile`
- `Event`
- `Group`
- `Page`
``` java
String entityId = ...;
mSimpleFacebook.getPosts(entityId, onPostsListener);
```

You can filter and get only `links`, `statuses`, `posts` or `tagged` by using:
``` java
String entityId = ...;
mSimpleFacebook.getPosts(entityId, PostType.STATUSES, onPostsListener);
```