<html><title>@yield('title', 'Commande')</title>
@section('header')
<h1>Café Montréal</h1>
@show
<main>@yield('content')</main>
@stack('footer')
</html>
