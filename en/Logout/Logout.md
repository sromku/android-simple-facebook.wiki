Initialize callback listener:
``` java
// logout listener
OnLogoutListener onLogoutListener = new OnLogoutListener() {

	@Override
	public void onLogout() {
		Log.i(TAG, "You are logged out");
	}

};
```

Logout:
``` java
mSimpleFacebook.logout(onLogoutListener);
```