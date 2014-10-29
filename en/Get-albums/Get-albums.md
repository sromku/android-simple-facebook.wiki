#### Get all albums

Initialize callback listener:
``` java
OnAlbumsListener onAlbumsListener = new OnAlbumsListener() {			
	@Override
	public void onComplete(List<Album> albums) {
		Log.i(TAG, "Number of albums = " + albums.size());
	}
	
	/* 
	 * You can override other methods here: 
	 * onThinking(), onFail(String reason), onException(Throwable throwable)
	 */		
};
```

Get my albums:
``` java
mSimpleFacebook.getAlbums(onAlbumsListener);
```

Get album of next entities by passing entity id:
- `Profile`
- `Page`
``` java
String entityId = ...;
mSimpleFacebook.getAlbums(entityId, onAlbumsListener);
```

#### Get one album

``` java
mSimpleFacebook.getAlbum(albumId, onAlbumListener);
```