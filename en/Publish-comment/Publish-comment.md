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

#### Comment with text

Build comment:
``` java
Comment comment = new Score.Comment()
	.setMessage("Test comment")
	.build();
```

Publish comment:
``` java
String postId = ...;
mSimpleFacebook.publish(postId, comment, onPublishListener);
```

And, the **result** is:

<p align="center">
  <img src="https://github.com/sromku/android-simple-facebook/wiki/images/publish_comment_text.png" alt="Published comment text"/>
</p>

#### Comment with image

Build comment:
``` java
Comment comment = new Score.Comment()
	.setAttachmentImageUrl("https://raw.githubusercontent.com/wiki/sromku/android-simple-facebook/images/publish_feed.png")
	.build();
```

Publish comment:
``` java
String postId = ...;
mSimpleFacebook.publish(postId, comment, onPublishListener);
```

And, the **result** is:

<p align="center">
  <img src="https://github.com/sromku/android-simple-facebook/wiki/images/publish_comment_image.png" alt="Published comment text"/>
</p>
