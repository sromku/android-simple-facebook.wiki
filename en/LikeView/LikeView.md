To use `LikeView` all you need to do is:

#### 1. Add this to your layout. Like this:

``` xml
<com.facebook.share.widget.LikeView
    android:id="@+id/like_view"
    android:layout_width="wrap_content"
    android:layout_height="wrap_content" >
</com.facebook.share.widget.LikeView>
```

#### 2. Set in your activity or fragment (just as any other view). 

``` java
mLikeView = (LikeView) findViewById(R.id.like_view);
mLikeView.setObjectId("1501124800143936");
```

**That's it**<br>
No need to add anything to `onActivityResult` and so on, since this lib already cares for this stuff. Make sure to call FacebookSdk.sdkInitialize() first.

#### Sample app ####
You will find the example with this button in the sample app. (Misc section)

This is what I got:
<p align="center">
  <img src="https://github.com/sromku/android-simple-facebook/wiki/images/like_view.png" alt="LikeView"/>
</p>

#### Reference ####
The full doc on facebook side: https://developers.facebook.com/docs/android/like-button