### Setup

1. Create new app on facebook side and set:
	- Set Android platform and add package name: `com.sromku.simple.fb.example`
	- Set Class name: `MainActivity`
	- Set key hash. To generate one, you can use keytool or use `Utils.getHashKey(context)` method in the library.

	<img src="https://raw.githubusercontent.com/sromku/android-simple-facebook/master/Refs/sample-app-dashboard.png" width="800"/>

2. Import the sample app project to Eclipse (or Android Studio). If something goes wrong, follow these [steps](https://github.com/sromku/android-simple-facebook#setup-project) also.

3. Open `strings.xml` and change to your application id that you see in facebook dashboard
	```
	<string name="app_id">728615400528729</string>
	```
4. Open `SampleApplication.java` class and change again the `APP_ID` to your value and `APP_NAMESPACE` to your value that appears in app faceboook dashboard.

	``` java
	private static final String APP_ID = "728615400528729";
	private static final String APP_NAMESPACE = "sromkuapp_vtwo";
	```

That's it, run the app :)