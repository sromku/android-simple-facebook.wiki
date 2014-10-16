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

Build score:
``` java
Score score = new Score.Builder()
	.setScore(25)
	.build();
```

Publish score:
``` java
mSimpleFacebook.publish(score, onPublishListener);
```