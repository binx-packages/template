@props(['primary' => false, 'href'])
<a href="{{ $href }}" {{ $attributes->merge(['class' => 'btn']) }}>{{ $slot }}@if ($primary) !@endif</a>
