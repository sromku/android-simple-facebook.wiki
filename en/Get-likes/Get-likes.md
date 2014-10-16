Initialize callback listener:
``` java
OnLikesListener onLikesListener = new OnLikesListener() {			
	@Override
	public void onComplete(List<Like> likes) {
		Log.i(TAG, "Number of likes = " + likes.size());
	}
	
	/* 
	 * You can override other methods here: 
	 * onThinking(), onFail(String reason), onException(Throwable throwable)
	 */		
};
```

Get likes of next entities by passing entity id:
- `Album`
- `Checkin`
- `Comment`
- `Photo`
- `Post`
- `Video`
``` java
String entityId = ...;
mSimpleFacebook.getLikes(entityId, onLikesListener);
```