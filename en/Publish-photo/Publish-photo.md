You can publish (upload) photo to default album or to any other album you have. <br>
`Photo` can be created from:<br>
- `Bitmap`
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

Build photo for publishing:
``` java
// This is the image you want to upload
Bitmap bitmap = ...

// create Photo instance and add some properties
Photo photo = new Photo.Builder()
	.setImage(bitmap)
	.setName("Screenshot from #android_simple_facebook sample application")
	.setPlace("110619208966868")
	.build();
```

Publish photo to **application** (default) album:
``` java
mSimpleFacebook.publish(photo, onPublishListener);
```

Publish photo to **specific** album:
``` java
String albumId = ...;

// publish photo to album
mSimpleFacebook.publish(photo, albumId, onPublishListener);
```