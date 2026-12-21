@extends('layouts.mail')

@section('title', 'Commande ' . $order->id)

@section('header')
@parent
<p>Bonjour {{ $order->name }}</p>
@endsection

@section('content')
@include('emails.lines', ['lines' => $order->lines])
<x-button href="https://example.com/orders/{{ $order->id }}" :primary="true" class="big">Voir</x-button>
@endsection

@push('footer')
<p>Merci</p>
@endpush
