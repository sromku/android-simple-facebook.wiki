Initialize callback listener:
``` java
OnPublishListener onPublishListener = new OnPublishListener() {
	@Override
	public void onComplete(String postId) {
		Log.i(TAG, "Published successfully");
	}

	/* 
	 * You can override other methods here: 
	 * onThinking(), onFail(String reason), onException(Throwable throwable)
	 */
};
```

Build like:
``` java
Like like = new Like.Builder().build();
```

Publish score:
``` java
String postId = ... ;
mSimpleFacebook.publish(postId, like, onPublishListener);
```

And, the **result** is:

<p align="center">
  <img src="https://github.com/sromku/android-simple-facebook/wiki/images/publish_like.png" alt="Published like"/>
</p>