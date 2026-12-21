@foreach ($lines as $line)
<li>{{ $line->item }}: {{ money($line->cents / 100) }}</li>
@endforeach
