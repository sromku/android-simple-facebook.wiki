Initialize callback listener:
``` java
OnTaggedPlacesListener onTaggedPlaces = new OnTaggedPlacesListener() {			
	@Override
	public void onComplete(List<PlaceTag> taggedPlaces) {
		Log.i(TAG, "Number of tags = " + taggedPlaces.size());
	}
	
	/* 
	 * You can override other methods here: 
	 * onThinking(), onFail(String reason), onException(Throwable throwable)
	 */		
};
```

Get my tagged places:
``` java
mSimpleFacebook.getTaggedPlaces(onTaggedPlaces);
```
