<?php

require_once __DIR__ . '/_executor.php';

return function () {
    $marker = $_SERVER['HTTP_QUEUE_MARKER'] ?? '';
    if ($marker !== '') {
        touch($marker);
    }

    usleep(((int) ($_GET['sleep'] ?? 500)) * 1000);
    echo 'done';
};
