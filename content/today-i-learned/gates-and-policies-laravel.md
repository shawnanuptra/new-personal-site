---
title: "Gates and Policies (Laravel)"
slug: gates-and-policies-laravel
description: "Authorization with Policies and Gate in Laravel."
publishedAt: "2024-02-12T19:59:00.000Z"
---

When authorizing access to different users, I found out that instead of doing this:
```php
// in Controller.php
public function items(Request $request, MyModel $model)
{
    $request_user_id = $request->user()->id;
    $model_user_id = $model->user_id;

    abort_if(
        $model_user_id != $request_user_id,
        403,
        "Forbidden."
    );

    return ModelResource::collection($model->items);
}
```
I found out that you can create Policies by using `artisan make:policy`, and it'll look like this:
```php
// App/Policies/ModelPolicy.php
use Illuminate\Auth\Access\Response;
// ..snip
public function view(User $user, Model $model): Response
{
    return $user->id === $model->user_id
        ? Response::allow()
        : Response::deny('You are forbidden to access this resource.');
}
```
In the `Controller.php`, it will be implemented like this:
```php
// in Controller.php
public function show(Model $model)
{
    // Uses ModelPolicy, the 'view' function
    Gate::authorize('view', $model);

    return new ModelResource($model);
}
```
