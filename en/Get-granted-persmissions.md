Get all permissions that user already granted:
``` java 
List<String> permissions = mSimpleFacebook.getGrantedPermissions();
```

Check if all permissions from configuration are granted:
``` java
boolean isAllGranted = mSimpleFacebook.isAllPermissionsGranted();
```