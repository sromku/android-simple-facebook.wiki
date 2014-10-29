Initialize callback listener:
``` java
OnPagesListener onPagesListener = new OnPagesListener() {			
	@Override
	public void onComplete(List<Page> movies) {
		Log.i(TAG, "Number of movies = " + movies.size());
	}

	/* 
	 * You can override other methods here: 
	 * onThinking(), onFail(String reason), onException(Throwable throwable)
	 */		
};
```

Get movies:
``` java
mSimpleFacebook.getMovies(onPagesListener);
```

#### Be specific and get what you need
By using this option, you define the properties you need, and you will get only them. Here, any property is possible to get.

Prepare the properties that you need:
``` java
Page.Properties properties = new Page.Properties.Builder()
	.add(Properties.ID)
	.add(Properties.NAME)
	.add(Properties.LINK)
	.build();
``` 

Get movies:
``` java		
mSimpleFacebook.getMovies(properties, onPagesListener);
```

#### Get movies of other users
If user's movies privacy is defined to public, then, you can access these movies, or if person is using your app and also accepted the same permissions:

Get movies:
``` java
mSimpleFacebook.getMovies(profileId, onPagesListener);
```

Same for properties:
``` java		
mSimpleFacebook.getMovies(profileId, properties, onPagesListener);
```