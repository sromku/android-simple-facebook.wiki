Initialize callback listener:
``` java
OnNotificationsListener onNotificationsListener = new OnNotificationsListener() {			
	@Override
	public void onComplete(List<Notification> notifications) {
		Log.i(TAG, "Number of notifications = " + notifications.size());
	}
	
	/* 
	 * You can override other methods here: 
	 * onThinking(), onFail(String reason), onException(Throwable throwable)
	 */		
};
```

Get notifications:
``` java
mSimpleFacebook.getNotifications(onNotificationsListener);
```
