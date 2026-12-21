<h1>Bonjour {{ $customer->name }}</h1>
<p>Commande n° {{ $id }} pour {{ upper($customer->city) }}</p>
<table>
@foreach ($lines as $line)
<tr class="{{ $loop->even ? 'even' : 'odd' }}"><td>{{ $line->item }}</td><td>{{ $line->qty }}</td><td>{{ $line->price }} $</td></tr>
@endforeach
</table>
@if ($note)
<p>{{ $note }}</p>
@endif
<p>Total : {{ $total }} $</p>
