Initialize callback listener:
``` java
OnPhotosListener onPhotosListener = new OnPhotosListener() {			
	@Override
	public void onComplete(List<Photo> photos) {
		Log.i(TAG, "Number of photos = " + photos.size());
	}
	
	/* 
	 * You can override other methods here: 
	 * onThinking(), onFail(String reason), onException(Throwable throwable)
	 */		
};
```

Get my photos:
``` java
mSimpleFacebook.getPhotos(onPhotosListener);
```

Get photos of next entities by passing entity id:
- `Profile`
- `Album`
- `Event`
- `Page`
``` java
String entityId = ...;
mSimpleFacebook.getPhotos(entityId, onPhotosListener);
```