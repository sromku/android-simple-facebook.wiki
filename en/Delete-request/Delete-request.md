Initialize callback listener:
``` java
OnDeleteListener onDeleteListener = new OnDeleteListener() {
	@Override
	public void onComplete(Void response) {
		Log.i(TAG, "Deleted successfully");
	}

	/* 
	 * You can override other methods here: 
	 * onThinking(), onFail(String reason), onException(Throwable throwable)
	 */
};
```

Delete request:
``` java
String requestId = ...;
mSimpleFacebook.deleteRequest(requestId, onDeleteListener);
```