### Without dialog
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

### With dialog
You can publish photo or up to 6 photos with dialog.

#### Important things:
* You can do it without login :sparkles:
* You can do it without permissions :sparkles:
* Currenly only **Bitmap** is supported
* `setName()` and `setPrivacy()` doesn't matter here, since it can be configured from dialog only
* You should verify that you have in you manifest `<provider>`. Read [setup project](Setup-project).

#### Publish one photo

Build photo for publishing:
``` java
// This is the image you want to upload
Bitmap bitmap = ...

// create Photo instance and add some properties
Photo photo = new Photo.Builder()
	.setImage(bitmap)
	.setPlace("110619208966868")
	.build();
```

Publish photo with dialog:
``` java
mSimpleFacebook.publish(photo, true, onPublishListener);
```

#### Publish up to 6 photos

Build photos for publishing:
``` java
List<Photo> photos = ...
```

Publish photos with dialog:
``` java
mSimpleFacebook.publish(photos, onPublishListener);
```

