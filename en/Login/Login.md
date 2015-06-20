Initialize callback listener:
``` java
OnLoginListener onLoginListener = new OnLoginListener() {

	@Override
	public void onLogin(String accessToken, List<Permission> acceptedPermissions, List<Permission> declinedPermissions) {
		// change the state of the button or do whatever you want
		Log.i(TAG, "Logged in");
	}
	
	@Override
	public void onCancel() {
		// user canceled the dialog
	}

	@Override
	public void onFail(String reason) {
		// failed to login
	}

	@Override
	public void onException(Throwable throwable) {
		// exception from facebook
	}

};
```

Login:
``` java
mSimpleFacebook.login(onLoginListener);
```