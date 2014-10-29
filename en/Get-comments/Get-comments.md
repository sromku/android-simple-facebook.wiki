#### Get all comments

Initialize callback listener:
``` java
OnCommentsListener onCommentsListener = new OnCommentsListener() {			
	@Override
	public void onComplete(List<Comment> comments) {
		Log.i(TAG, "Number of comments = " + comments.size());
	}
	
	/* 
	 * You can override other methods here: 
	 * onThinking(), onFail(String reason), onException(Throwable throwable)
	 */		
};
```

Get comments of next entities by passing entity id:
- `Album`
- `Checkin`
- `Comment`
- `Photo`
- `Post`
- `Video`
``` java
String entityId = ...;
mSimpleFacebook.getComments(entityId, onCommentsListener);
```

#### Get one comment

``` java
mSimpleFacebook.getComment(commentId, onCommentsListener);
```