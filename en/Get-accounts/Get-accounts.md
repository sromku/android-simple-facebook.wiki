Get pages of which the current user is an admin.

Initialize callback listener:
``` java
OnAccountsListener onAccountsListener = new OnAccountsListener() {			
	@Override
	public void onComplete(List<Account> accounts) {
		Log.i(TAG, "Number of accounts = " + accounts.size());
	}

	/* 
	 * You can override other methods here: 
	 * onThinking(), onFail(String reason), onException(Throwable throwable)
	 */			
};
```

Get my accounts:
``` java
mSimpleFacebook.getAccounts(onAccountsListener);
```