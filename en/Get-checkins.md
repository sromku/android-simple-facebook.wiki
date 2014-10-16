Initialize callback listener:
``` java
OnCheckinsListener onCheckinsListener = new OnCheckinsListener() {			
	@Override
	public void onComplete(List<Checkin> checkins) {
		Log.i(TAG, "Number of checkins = " + checkins.size());
	}
	
	/* 
	 * You can override other methods here: 
	 * onThinking(), onFail(String reason), onException(Throwable throwable)
	 */		
};
```

Get my checkins:
``` java
mSimpleFacebook.getCheckins(onCheckinsListener);
```

Get checkins of next entities by passing entity id:
- `Profile`
- `Page`
``` java
String entityId = ...;
mSimpleFacebook.getCheckins(entityId, onCheckinsListener);
```
