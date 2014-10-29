Initialize callback listener:
``` java
OnAppRequestsListener onAppRequestsListener = new OnAppRequestsListener() {			
	@Override
	public void onComplete(List<AppRequest> appRequests) {
		Log.i(TAG, "Number of app requests = " + appRequests.size());
	}
	
	/* 
	 * You can override other methods here: 
	 * onThinking(), onFail(String reason), onException(Throwable throwable)
	 */		
};
```

Get request:
``` java
mSimpleFacebook.getAppRequests(onAppRequestsListener);
```
