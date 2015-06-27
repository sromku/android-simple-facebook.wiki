Recently facebook released new feature to support user authorization from Smart devices. Smart TV, for example.

The doc: https://developers.facebook.com/docs/facebook-login/for-devices

The flow:

1. Enable `Login from Devices` in [`OAuth Settings`](https://developers.facebook.com/apps/89000000000000/settings/advanced/) pane from app settings dashboard. 

2. Connect Device

	Here, we don't need to login or anything with this lib. We can just call for this method.
	Just set a **permissions** (scope), that user that is connected via the device will need.

	``` java
	Permission[] permissions = new Permission[] {
	    Permission.PUBLIC_PROFILE,
	};	

	SimpleFacebook.getInstance().connectDevice(permissions, new OnConnectDeviceListener() {
		@Override
	    public void onComplete(Device device) {
	        
	        // this is the code, that user should use in next step
	        String userCode = device.getUserCode();

	        // this is internal code for us to check if user made the next step
            String authorizationCode = device.getAuthorizationCode();
	    }
	});
	```

3. Now, user should take the `userCode` from previous step and put manually in https://www.facebook.com/device
