Initialize callback listener:
``` java
OnVideosListener onVideosListener = new OnVideosListener() {			
	@Override
	public void onComplete(List<Video> videos) {
		Log.i(TAG, "Number of videos = " + videos.size());
	}
	
	/* 
	 * You can override other methods here: 
	 * onThinking(), onFail(String reason), onException(Throwable throwable)
	 */		
};
```

Get my videos:
``` java
mSimpleFacebook.getVideos(onVideosListener);
```

Get videos of next entities by passing entity id:
- `Profile`
- `Event`
- `Page`
``` java
String entityId = ...;
mSimpleFacebook.getVideos(entityId, onVideosListener);
```