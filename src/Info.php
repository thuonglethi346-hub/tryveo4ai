<?php

namespace Backlink;

final class Info
{
    public const VERSION = '0.1.0';
    public const WEBSITE = 'https://tryveo4ai.org';

    public static function getInfo(): array
    {
        return [
            'name' => 'tryveo4ai',
            'version' => self::VERSION,
            'website' => self::WEBSITE,
            'description' => 'Tryveo4AI official website and AI tools platform - SEO backlink package.',
        ];
    }

    public static function getPlatformUrl(): string
    {
        return self::WEBSITE;
    }
}
