Initialize callback listener:
``` java
OnStoryObjectsListener onStoryObjectsListener = new OnStoryObjectsListener() {			
	@Override
	public void onComplete(List<StoryObject> storyObjects) {
		Log.i(TAG, "Number of notifications = " + notifications.size());
	}
	
	/* 
	 * You can override other methods here: 
	 * onThinking(), onFail(String reason), onException(Throwable throwable)
	 */		
};
```

Get hosted story objects:
``` java
String objectName = ... ;
mSimpleFacebook.getStoryObjects(objectName, onStoryObjectsListener);
```
