To use `LikeView` all you need to do is:

#### 1. Add it to your layout. Like this:

``` xml
<com.facebook.widget.LikeView
    android:id="@+id/like_view"
    android:layout_width="wrap_content"
    android:layout_height="wrap_content" >
</com.facebook.widget.LikeView>
```

#### 2. Set it in your activity or fragment (just as any other view)

``` java
mLikeView = (LikeView) view.findViewById(R.id.like_view);
mLikeView.setObjectId("1501124800143936");
```

**That's it**<br>
You don't need to add something to `onActivityResult` and so on, since this lib already care for this stuff.

#### Sample app ####
You will find the example with this button in sample app. (Misc section)

This is what I got:
<p align="center">
  <img src="https://github.com/sromku/android-simple-facebook/wiki/images/like_view.png.png" alt="LikeView"/>
</p>

#### Reference ####
The full doc on facebook side: https://developers.facebook.com/docs/android/like-button