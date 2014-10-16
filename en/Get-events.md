Initialize callback listener:
``` java
OnEventsListener onEventsListener = new OnEventsListener() {			
	@Override
	public void onComplete(List<Event> events) {
		Log.i(TAG, "Number of events = " + events.size());
	}
	
	/* 
	 * You can override other methods here: 
	 * onThinking(), onFail(String reason), onException(Throwable throwable)
	 */		
};
```

Get my events that I replied as 'attending':
``` java
mSimpleFacebook.getEvents(EventDecision.ATTENDING, onEventsListener);
```

Get attending events of next entities by passing entity id:
- `Profile`
- `Page`
- `Group`
``` java
String entityId = ...;
mSimpleFacebook.getEvents(entityId, EventDecision.ATTENDING, onEventsListener);
```