You can publish (upload) a video only to the default "Videos" album. <br>
`Video` can be created from:<br>
- `File`
- `byte[]`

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

Build video for publishing:
``` java
File videoFile = ...

// create a Video instance and add some properties
Video video = new Video.Builder()
	.setVideo(videoFile)
	.setDescription("Video from #android_simple_facebook sample application")
	.setName("Cool video")
	.build();
```

Publish video to "Videos" album
``` java
mSimpleFacebook.publish(video, onPublishListener);
```