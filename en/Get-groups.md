Initialize callback listener:
``` java
OnGroupsListener onGroupsListener = new OnGroupsListener() {			
	@Override
	public void onComplete(List<Group> groups) {
		Log.i(TAG, "Number of groups = " + groups.size());
	}
	
	/* 
	 * You can override other methods here: 
	 * onThinking(), onFail(String reason), onException(Throwable throwable)
	 */		
};
```

Get my groups:
``` java
mSimpleFacebook.getGroups(onGroupsListener);
```

Get groups of next entities by passing entity id:
- `Profile`
``` java
String entityId = ...;
mSimpleFacebook.getGroups(entityId, onGroupsListener);
```