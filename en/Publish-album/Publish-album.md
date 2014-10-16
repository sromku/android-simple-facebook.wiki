Create new album.<br>

Initialize callback listener:
``` java
OnPublishListener onPublishListener = new OnPublishListener() {
	@Override
	public void onComplete(String id) {
		Log.i(TAG, "Published successfully. id = " + id);
	}

	/* 
	 * You can override other methods here: 
	 * onThinking(), onFail(String reason), onException(Throwable throwable)
	 */
};
```

Build album for publishing:
``` java
// create Album instance and add some properties
Album album = new Album.Builder()
  .setName("Album name")
  .setMessage("Album create by #android_simple_facebook sample application")
  .build();
```

Create album:
``` java
mSimpleFacebook.publish(album, onPublishListener);
```